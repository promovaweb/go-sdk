# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/n8n`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 4 pacote(s), 317 tipo(s), 44 função(ões), 342 método(s), 1 constante(s), 14 variável(is)

## Pacote `n8n`

```go
import "github.com/promovaweb/go-sdk/connectors/n8n"
```

Package n8n provides a Go SDK for the n8n Public API (/api/v1)
and n8n Webhooks (/webhook, /webhook-test, and /webhook-waiting).

The SDK targets self-hosted n8n instances (v2.x and v3.x, verified against
n8n 3.7.9) as well as n8n Cloud. Because each deployment has its own host
and optional reverse-proxy subpath (for example, "https://ops.example.com/n8n"),
callers must pass [WithBaseURL] or set the N8N_BASE_URL environment variable.

Public API requests authenticate with [WithAPIKey] (X-N8N-API-KEY) or
[WithBearerToken]. Webhook calls issued via [Client.Webhooks] never send the
Public API key and instead use per-call [WebhookAuth] credentials matching
the target Webhook node.

### Constantes

- `Version` = `"0.2.2"`: Version is the semantic version of the n8n Go SDK.

### Variáveis e Erros

- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrIdempotencyKeyUnsupported`: ErrIdempotencyKeyUnsupported is returned before sending an HTTP request when
- `ErrMissingBaseURL`: ErrMissingBaseURL is returned by [NewClient] or [NewClientFromEnv] when no
- `ErrMissingCredentials`: ErrMissingCredentials is returned by [NewClientFromEnv] when neither
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrStreamIdleTimeout`: ErrStreamIdleTimeout is returned when a streaming upload or download makes no
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrWebhookNotRegistered`: ErrWebhookNotRegistered is returned when a test webhook (/webhook-test/...)
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable is returned when a write or side-effecting

### Tipos

#### `type AIPreference` (struct)

```go
type AIPreference struct {
	// ID is the unique preference UUID.
	ID string `json:"id,omitempty"`
	// Scope is the preference scope ("user", "project", or "instance").
	Scope string `json:"scope"`
	// Content is the preference instruction text.
	Content string `json:"content"`
	// ProjectID is the owning project ID when Scope is "project".
	ProjectID Nullable[string] `json:"projectId,omitzero"`
	// UserID is the owning user UUID when Scope is "user".
	UserID Nullable[string] `json:"userId,omitzero"`
	// Source indicates how the preference was created ("ui", "aia", "mcp", "api", "import").
	Source string `json:"source,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AIPreference represents an AI preference rule scoped to a user, project, or
instance.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique preference UUID.
- `Scope` (`string`) — tag ``json:"scope"``: Scope is the preference scope ("user", "project", or "instance").
- `Content` (`string`) — tag ``json:"content"``: Content is the preference instruction text.
- `ProjectID` (`Nullable[string]`) — tag ``json:"projectId,omitzero"``: ProjectID is the owning project ID when Scope is "project".
- `UserID` (`Nullable[string]`) — tag ``json:"userId,omitzero"``: UserID is the owning user UUID when Scope is "user".
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source indicates how the preference was created ("ui", "aia", "mcp", "api", "import").
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp string.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp string.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p AIPreference) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes an [AIPreference] including any unknown fields preserved in Extra.

```go
func (p *AIPreference) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [AIPreference] and preserves unknown fields in Extra.

#### `type AIPreferenceListOptions` (struct)

```go
type AIPreferenceListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Scope filters preferences by scope ("user", "project", or "instance").
	Scope string
	// ProjectID filters preferences belonging to a specific project.
	ProjectID string
}
```

AIPreferenceListOptions configures [AIPreferencesService.List] and
[AIPreferencesService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Scope` (`string`): Scope filters preferences by scope ("user", "project", or "instance").
- `ProjectID` (`string`): ProjectID filters preferences belonging to a specific project.

#### `type AIPreferencesService` (struct)

```go
type AIPreferencesService struct {
	// client is the owning SDK client.
	client *Client
}
```

AIPreferencesService provides CRUD operations on n8n AI preferences.

**Métodos:**

```go
func (s *AIPreferencesService) All(ctx context.Context, opts AIPreferenceListOptions) iter.Seq2[AIPreference, error]
```

- **Parâmetros:** `ctx context.Context`, `opts AIPreferenceListOptions`
- **Retornos:** `iter.Seq2[AIPreference, error]`

All returns an iterator over all AI preferences matching opts.

```go
func (s *AIPreferencesService) Create(ctx context.Context, in AIPreference, opts ...CallOption) (*AIPreference, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AIPreference`, `opts ...CallOption`
- **Retornos:** `*AIPreference`, `*Response`, `error`

Create creates a new AI preference. Read-only fields and Extra on in are omitted.

```go
func (s *AIPreferencesService) Delete(ctx context.Context, aiPreferenceID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `aiPreferenceID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Delete permanently deletes an AI preference by UUID. This operation deletes
data and is never retried automatically unless [WithIdempotencyKey] is
supplied.

```go
func (s *AIPreferencesService) Get(ctx context.Context, aiPreferenceID string) (*AIPreference, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `aiPreferenceID string`
- **Retornos:** `*AIPreference`, `*Response`, `error`

Get retrieves an AI preference by UUID.

```go
func (s *AIPreferencesService) List(ctx context.Context, opts AIPreferenceListOptions) (Page[AIPreference], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts AIPreferenceListOptions`
- **Retornos:** `Page[AIPreference]`, `*Response`, `error`

List returns a single page of AI preferences.

```go
func (s *AIPreferencesService) Update(ctx context.Context, aiPreferenceID string, in AIPreference, opts ...CallOption) (*AIPreference, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `aiPreferenceID string`, `in AIPreference`, `opts ...CallOption`
- **Retornos:** `*AIPreference`, `*Response`, `error`

Update replaces an existing AI preference by UUID. Read-only fields and
Extra on in are omitted.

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

APIError represents an HTTP error response returned by the n8n API.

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

#### `type Agent` (struct)

```go
type Agent struct {
	// ID is the unique agent identifier.
	ID string `json:"id,omitempty"`
	// Name is the agent display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// ParentFolderID is the optional parent folder identifier.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// ParentFolder holds embedded parent folder metadata when returned.
	ParentFolder *Folder `json:"parentFolder,omitempty"`
	// Project holds embedded project summary metadata when returned.
	Project *ProjectSummary `json:"project,omitempty"`
	// AvailableInMCP exposes the agent via MCP when true.
	AvailableInMCP bool `json:"availableInMCP,omitempty"`
	// IsArchived reports whether the agent is archived.
	IsArchived bool `json:"isArchived,omitempty"`
	// IsRunnable reports whether the agent is ready to run.
	IsRunnable bool `json:"isRunnable,omitempty"`
	// Adopted reports whether the agent has been adopted.
	Adopted bool `json:"adopted,omitempty"`
	// CollectTraces controls trace collection for the agent.
	CollectTraces bool `json:"collectTraces,omitempty"`
	// HasPublishHistory reports whether the agent has been published before.
	HasPublishHistory bool `json:"hasPublishHistory,omitempty"`
	// HasVersionHistory reports whether the agent has saved version history.
	HasVersionHistory bool `json:"hasVersionHistory,omitempty"`
	// VersionID is the current draft version identifier.
	VersionID string `json:"versionId,omitempty"`
	// ActiveVersionID is the currently published version identifier.
	ActiveVersionID string `json:"activeVersionId,omitempty"`
	// ActiveVersion holds active version integration metadata.
	ActiveVersion *AgentActiveVersion `json:"activeVersion,omitempty"`
	// Config holds the agent configuration payload.
	Config json.RawMessage `json:"config,omitempty"`
	// ConfigHash is the server hash of Config for optimistic concurrency.
	ConfigHash string `json:"configHash,omitempty"`
	// BaseConfigHash is the expected prior config hash when updating an agent.
	BaseConfigHash string `json:"baseConfigHash,omitempty"`
	// Tools holds the tools configuration attached to the agent.
	Tools json.RawMessage `json:"tools,omitempty"`
	// Skills holds skills attached to the agent.
	Skills json.RawMessage `json:"skills,omitempty"`
	// SkillHashes holds hashes of attached skills.
	SkillHashes json.RawMessage `json:"skillHashes,omitempty"`
	// SkillVersions holds version mappings for attached skills.
	SkillVersions json.RawMessage `json:"skillVersions,omitempty"`
	// OutdatedSkillIDs lists IDs of skills that have newer versions available.
	OutdatedSkillIDs []string `json:"outdatedSkillIds,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Agent represents an n8n Agent (v3+).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique agent identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the agent display name.
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID is the owning project identifier.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the optional parent folder identifier.
- `ParentFolder` (`*Folder`) — tag ``json:"parentFolder,omitempty"``: ParentFolder holds embedded parent folder metadata when returned.
- `Project` (`*ProjectSummary`) — tag ``json:"project,omitempty"``: Project holds embedded project summary metadata when returned.
- `AvailableInMCP` (`bool`) — tag ``json:"availableInMCP,omitempty"``: AvailableInMCP exposes the agent via MCP when true.
- `IsArchived` (`bool`) — tag ``json:"isArchived,omitempty"``: IsArchived reports whether the agent is archived.
- `IsRunnable` (`bool`) — tag ``json:"isRunnable,omitempty"``: IsRunnable reports whether the agent is ready to run.
- `Adopted` (`bool`) — tag ``json:"adopted,omitempty"``: Adopted reports whether the agent has been adopted.
- `CollectTraces` (`bool`) — tag ``json:"collectTraces,omitempty"``: CollectTraces controls trace collection for the agent.
- `HasPublishHistory` (`bool`) — tag ``json:"hasPublishHistory,omitempty"``: HasPublishHistory reports whether the agent has been published before.
- `HasVersionHistory` (`bool`) — tag ``json:"hasVersionHistory,omitempty"``: HasVersionHistory reports whether the agent has saved version history.
- `VersionID` (`string`) — tag ``json:"versionId,omitempty"``: VersionID is the current draft version identifier.
- `ActiveVersionID` (`string`) — tag ``json:"activeVersionId,omitempty"``: ActiveVersionID is the currently published version identifier.
- `ActiveVersion` (`*AgentActiveVersion`) — tag ``json:"activeVersion,omitempty"``: ActiveVersion holds active version integration metadata.
- `Config` (`json.RawMessage`) — tag ``json:"config,omitempty"``: Config holds the agent configuration payload.
- `ConfigHash` (`string`) — tag ``json:"configHash,omitempty"``: ConfigHash is the server hash of Config for optimistic concurrency.
- `BaseConfigHash` (`string`) — tag ``json:"baseConfigHash,omitempty"``: BaseConfigHash is the expected prior config hash when updating an agent.
- `Tools` (`json.RawMessage`) — tag ``json:"tools,omitempty"``: Tools holds the tools configuration attached to the agent.
- `Skills` (`json.RawMessage`) — tag ``json:"skills,omitempty"``: Skills holds skills attached to the agent.
- `SkillHashes` (`json.RawMessage`) — tag ``json:"skillHashes,omitempty"``: SkillHashes holds hashes of attached skills.
- `SkillVersions` (`json.RawMessage`) — tag ``json:"skillVersions,omitempty"``: SkillVersions holds version mappings for attached skills.
- `OutdatedSkillIDs` (`[]string`) — tag ``json:"outdatedSkillIds,omitempty"``: OutdatedSkillIDs lists IDs of skills that have newer versions available.
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp string.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp string.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (a Agent) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes an [Agent] including any unknown fields preserved in Extra.

```go
func (a *Agent) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [Agent] and preserves unknown fields in Extra.

#### `type AgentActiveVersion` (struct)

```go
type AgentActiveVersion struct {
	// VersionID is the published version identifier.
	VersionID string `json:"versionId"`
	// Integrations lists integrations configured in the active version.
	Integrations []AgentIntegration `json:"integrations,omitempty"`
}
```

AgentActiveVersion summarizes the published version of an [Agent].

**Campos:**

- `VersionID` (`string`) — tag ``json:"versionId"``: VersionID is the published version identifier.
- `Integrations` (`[]AgentIntegration`) — tag ``json:"integrations,omitempty"``: Integrations lists integrations configured in the active version.

#### `type AgentCreate` (struct)

```go
type AgentCreate struct {
	// Name is the display name for the new agent.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// AvailableInMCP exposes the agent via MCP when true.
	AvailableInMCP *bool `json:"availableInMCP,omitempty"`
	// Config holds the agent configuration object.
	Config json.RawMessage `json:"config,omitempty"`
	// Tools holds the tools configuration object.
	Tools json.RawMessage `json:"tools,omitempty"`
}
```

AgentCreate holds parameters for [AgentsService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the display name for the new agent.
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID is the owning project identifier.
- `AvailableInMCP` (`*bool`) — tag ``json:"availableInMCP,omitempty"``: AvailableInMCP exposes the agent via MCP when true.
- `Config` (`json.RawMessage`) — tag ``json:"config,omitempty"``: Config holds the agent configuration object.
- `Tools` (`json.RawMessage`) — tag ``json:"tools,omitempty"``: Tools holds the tools configuration object.

#### `type AgentExecution` (struct)

```go
type AgentExecution struct {
	// ExecutionID is the unique execution identifier.
	ExecutionID string `json:"executionId"`
	// SessionID is the conversation session identifier.
	SessionID string `json:"sessionId"`
	// Status is the execution status.
	Status string `json:"status"`
	// Source identifies what triggered the agent execution.
	Source string `json:"source,omitempty"`
	// Usage reports token usage and cost.
	Usage *AgentUsage `json:"usage,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// StartedAt is the start timestamp string.
	StartedAt string `json:"startedAt,omitempty"`
	// StoppedAt is the stop timestamp string.
	StoppedAt string `json:"stoppedAt,omitempty"`
}
```

AgentExecution represents a single execution record in
[AgentsService.ListExecutions].

**Campos:**

- `ExecutionID` (`string`) — tag ``json:"executionId"``: ExecutionID is the unique execution identifier.
- `SessionID` (`string`) — tag ``json:"sessionId"``: SessionID is the conversation session identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the execution status.
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source identifies what triggered the agent execution.
- `Usage` (`*AgentUsage`) — tag ``json:"usage,omitempty"``: Usage reports token usage and cost.
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp string.
- `StartedAt` (`string`) — tag ``json:"startedAt,omitempty"``: StartedAt is the start timestamp string.
- `StoppedAt` (`string`) — tag ``json:"stoppedAt,omitempty"``: StoppedAt is the stop timestamp string.

#### `type AgentExecutionListOptions` (struct)

```go
type AgentExecutionListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// SessionID filters executions by conversation session ID.
	SessionID string
	// Status filters executions by status ("running", "success", "error", "cancelled", "interrupted", "awaiting").
	Status string
}
```

AgentExecutionListOptions configures [AgentsService.ListExecutions].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `SessionID` (`string`): SessionID filters executions by conversation session ID.
- `Status` (`string`): Status filters executions by status ("running", "success", "error", "cancelled", "interrupted", "awaiting").

#### `type AgentIntegration` (struct)

```go
type AgentIntegration struct {
	// Type is the integration type identifier.
	Type string `json:"type"`
	// CredentialID is the credential identifier bound to the integration.
	CredentialID string `json:"credentialId,omitempty"`
	// Settings holds integration-specific settings.
	Settings json.RawMessage `json:"settings,omitempty"`
	// Approval holds human-in-the-loop approval settings.
	Approval json.RawMessage `json:"approval,omitempty"`
}
```

AgentIntegration describes an integration bound to an active [Agent] version.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the integration type identifier.
- `CredentialID` (`string`) — tag ``json:"credentialId,omitempty"``: CredentialID is the credential identifier bound to the integration.
- `Settings` (`json.RawMessage`) — tag ``json:"settings,omitempty"``: Settings holds integration-specific settings.
- `Approval` (`json.RawMessage`) — tag ``json:"approval,omitempty"``: Approval holds human-in-the-loop approval settings.

#### `type AgentListOptions` (struct)

```go
type AgentListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// ProjectID filters agents belonging to a specific project.
	ProjectID string
}
```

AgentListOptions configures [AgentsService.List] and [AgentsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `ProjectID` (`string`): ProjectID filters agents belonging to a specific project.

#### `type AgentPublishRequest` (struct)

```go
type AgentPublishRequest struct {
	// VersionID is the optional agent version ID to publish.
	VersionID string `json:"versionId,omitempty"`
}
```

AgentPublishRequest holds parameters for [AgentsService.Publish].

**Campos:**

- `VersionID` (`string`) — tag ``json:"versionId,omitempty"``: VersionID is the optional agent version ID to publish.

#### `type AgentRunRequest` (struct)

```go
type AgentRunRequest struct {
	// Message is the input prompt or message sent to the agent.
	Message string `json:"message"`
	// SessionID optionally continues an existing conversation session.
	SessionID string `json:"sessionId,omitempty"`
}
```

AgentRunRequest holds parameters for [AgentsService.Run].

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message is the input prompt or message sent to the agent.
- `SessionID` (`string`) — tag ``json:"sessionId,omitempty"``: SessionID optionally continues an existing conversation session.

#### `type AgentRunResponse` (struct)

```go
type AgentRunResponse struct {
	// ExecutionID is the unique execution identifier.
	ExecutionID string `json:"executionId"`
	// SessionID is the conversation session identifier.
	SessionID string `json:"sessionId"`
	// Status is the execution status ("running", "success", "error", "cancelled", "interrupted", "awaiting").
	Status string `json:"status"`
	// Response is the agent's text response.
	Response string `json:"response"`
	// Error holds any error message when Status is "error".
	Error string `json:"error,omitempty"`
	// Usage reports token usage and cost.
	Usage *AgentUsage `json:"usage,omitempty"`
}
```

AgentRunResponse is returned by [AgentsService.Run].

**Campos:**

- `ExecutionID` (`string`) — tag ``json:"executionId"``: ExecutionID is the unique execution identifier.
- `SessionID` (`string`) — tag ``json:"sessionId"``: SessionID is the conversation session identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the execution status ("running", "success", "error", "cancelled", "interrupted", "awaiting").
- `Response` (`string`) — tag ``json:"response"``: Response is the agent's text response.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error holds any error message when Status is "error".
- `Usage` (`*AgentUsage`) — tag ``json:"usage,omitempty"``: Usage reports token usage and cost.

#### `type AgentStopExecutionResponse` (struct)

```go
type AgentStopExecutionResponse struct {
	// ExecutionID is the stopped execution identifier.
	ExecutionID string `json:"executionId"`
	// Status is the resulting status (including "cancel_requested").
	Status string `json:"status"`
}
```

AgentStopExecutionResponse is returned by [AgentsService.StopExecution].

**Campos:**

- `ExecutionID` (`string`) — tag ``json:"executionId"``: ExecutionID is the stopped execution identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the resulting status (including "cancel_requested").

#### `type AgentUsage` (struct)

```go
type AgentUsage struct {
	// PromptTokens is the number of input prompt tokens consumed.
	PromptTokens *float64 `json:"promptTokens,omitempty"`
	// CompletionTokens is the number of output completion tokens generated.
	CompletionTokens *float64 `json:"completionTokens,omitempty"`
	// TotalTokens is the total number of tokens consumed.
	TotalTokens *float64 `json:"totalTokens,omitempty"`
	// Cost is the estimated monetary cost for the execution, if reported.
	Cost *float64 `json:"cost,omitempty"`
}
```

AgentUsage reports token usage and cost for an agent execution.

**Campos:**

- `PromptTokens` (`*float64`) — tag ``json:"promptTokens,omitempty"``: PromptTokens is the number of input prompt tokens consumed.
- `CompletionTokens` (`*float64`) — tag ``json:"completionTokens,omitempty"``: CompletionTokens is the number of output completion tokens generated.
- `TotalTokens` (`*float64`) — tag ``json:"totalTokens,omitempty"``: TotalTokens is the total number of tokens consumed.
- `Cost` (`*float64`) — tag ``json:"cost,omitempty"``: Cost is the estimated monetary cost for the execution, if reported.

#### `type AgentVersion` (struct)

```go
type AgentVersion struct {
	// AgentID is the owning agent identifier.
	AgentID string `json:"agentId"`
	// VersionID is the unique version identifier.
	VersionID string `json:"versionId"`
	// Name is the optional version name.
	Name string `json:"name,omitempty"`
	// Description is the optional version description.
	Description string `json:"description,omitempty"`
	// Author is the author of this version.
	Author string `json:"author,omitempty"`
	// IsActive reports whether this version is currently published.
	IsActive bool `json:"isActive,omitempty"`
	// IsCurrent reports whether this version is the current draft.
	IsCurrent bool `json:"isCurrent,omitempty"`
	// LastPublished holds publication metadata when published.
	LastPublished *AgentVersionPublishInfo `json:"lastPublished,omitempty"`
	// Config holds the version's agent configuration (returned on GetVersion).
	Config json.RawMessage `json:"config,omitempty"`
	// Tools holds the version's tools configuration (returned on GetVersion).
	Tools json.RawMessage `json:"tools,omitempty"`
	// Skills holds the version's skills configuration (returned on GetVersion).
	Skills json.RawMessage `json:"skills,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AgentVersion represents a saved version snapshot of an [Agent].

**Campos:**

- `AgentID` (`string`) — tag ``json:"agentId"``: AgentID is the owning agent identifier.
- `VersionID` (`string`) — tag ``json:"versionId"``: VersionID is the unique version identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the optional version name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional version description.
- `Author` (`string`) — tag ``json:"author,omitempty"``: Author is the author of this version.
- `IsActive` (`bool`) — tag ``json:"isActive,omitempty"``: IsActive reports whether this version is currently published.
- `IsCurrent` (`bool`) — tag ``json:"isCurrent,omitempty"``: IsCurrent reports whether this version is the current draft.
- `LastPublished` (`*AgentVersionPublishInfo`) — tag ``json:"lastPublished,omitempty"``: LastPublished holds publication metadata when published.
- `Config` (`json.RawMessage`) — tag ``json:"config,omitempty"``: Config holds the version's agent configuration (returned on GetVersion).
- `Tools` (`json.RawMessage`) — tag ``json:"tools,omitempty"``: Tools holds the version's tools configuration (returned on GetVersion).
- `Skills` (`json.RawMessage`) — tag ``json:"skills,omitempty"``: Skills holds the version's skills configuration (returned on GetVersion).
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp string.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp string.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (v AgentVersion) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes an [AgentVersion] including any unknown fields preserved in Extra.

```go
func (v *AgentVersion) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [AgentVersion] and preserves unknown fields in Extra.

#### `type AgentVersionPublishInfo` (struct)

```go
type AgentVersionPublishInfo struct {
	// Author is the publisher's name or identifier.
	Author string `json:"author"`
	// CreatedAt is the publication timestamp string.
	CreatedAt string `json:"createdAt"`
	// IsLegacy reports whether this publication predates the v3 format.
	IsLegacy bool `json:"isLegacy"`
}
```

AgentVersionPublishInfo records when an agent version was last published.

**Campos:**

- `Author` (`string`) — tag ``json:"author"``: Author is the publisher's name or identifier.
- `CreatedAt` (`string`) — tag ``json:"createdAt"``: CreatedAt is the publication timestamp string.
- `IsLegacy` (`bool`) — tag ``json:"isLegacy"``: IsLegacy reports whether this publication predates the v3 format.

#### `type AgentsService` (struct)

```go
type AgentsService struct {
	// client is the owning SDK client.
	client *Client
}
```

AgentsService provides operations on n8n Agents, versions, and executions.
Available in n8n v3+.

**Métodos:**

```go
func (s *AgentsService) All(ctx context.Context, opts AgentListOptions) iter.Seq2[Agent, error]
```

- **Parâmetros:** `ctx context.Context`, `opts AgentListOptions`
- **Retornos:** `iter.Seq2[Agent, error]`

All returns an iterator over all agents matching opts (n8n v3+).

```go
func (s *AgentsService) Archive(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `opts ...CallOption`
- **Retornos:** `*Agent`, `*Response`, `error`

Archive archives an agent (n8n v3+).

```go
func (s *AgentsService) Create(ctx context.Context, in AgentCreate, opts ...CallOption) (*Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in AgentCreate`, `opts ...CallOption`
- **Retornos:** `*Agent`, `*Response`, `error`

Create creates a new agent (n8n v3+).

```go
func (s *AgentsService) Delete(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `opts ...CallOption`
- **Retornos:** `*Agent`, `*Response`, `error`

Delete permanently deletes an agent (n8n v3+). This operation deletes data
and is never retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *AgentsService) Get(ctx context.Context, agentID string) (*Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`
- **Retornos:** `*Agent`, `*Response`, `error`

Get retrieves an agent by ID (n8n v3+).

```go
func (s *AgentsService) GetVersion(ctx context.Context, agentID, versionID string) (*AgentVersion, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `versionID string`
- **Retornos:** `*AgentVersion`, `*Response`, `error`

GetVersion retrieves a specific saved version of an agent (n8n v3+).

```go
func (s *AgentsService) List(ctx context.Context, opts AgentListOptions) (Page[Agent], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts AgentListOptions`
- **Retornos:** `Page[Agent]`, `*Response`, `error`

List returns a single page of agents (n8n v3+).

```go
func (s *AgentsService) ListExecutions(ctx context.Context, agentID string, opts AgentExecutionListOptions) (Page[AgentExecution], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `opts AgentExecutionListOptions`
- **Retornos:** `Page[AgentExecution]`, `*Response`, `error`

ListExecutions returns a single page of executions for an agent (n8n v3+).

```go
func (s *AgentsService) ListVersions(ctx context.Context, agentID string, opts ListOptions) (Page[AgentVersion], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `opts ListOptions`
- **Retornos:** `Page[AgentVersion]`, `*Response`, `error`

ListVersions returns a single page of saved versions for an agent (n8n v3+).

```go
func (s *AgentsService) Publish(ctx context.Context, agentID string, in *AgentPublishRequest, opts ...CallOption) (*Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `in *AgentPublishRequest`, `opts ...CallOption`
- **Retornos:** `*Agent`, `*Response`, `error`

Publish publishes an agent version (n8n v3+). Because publishing makes the
agent live, it is never retried automatically unless [WithIdempotencyKey] is
supplied.

```go
func (s *AgentsService) Run(ctx context.Context, agentID string, in AgentRunRequest, opts ...CallOption) (*AgentRunResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `in AgentRunRequest`, `opts ...CallOption`
- **Retornos:** `*AgentRunResponse`, `*Response`, `error`

Run executes an agent with a message (n8n v3+). Because this runs the agent
and may invoke tools with external side effects, it is never retried
automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *AgentsService) StopExecution(ctx context.Context, agentID, executionID string, opts ...CallOption) (*AgentStopExecutionResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `executionID string`, `opts ...CallOption`
- **Retornos:** `*AgentStopExecutionResponse`, `*Response`, `error`

StopExecution stops a running agent execution (n8n v3+). This operation
interrupts a live execution and is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *AgentsService) Unarchive(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `opts ...CallOption`
- **Retornos:** `*Agent`, `*Response`, `error`

Unarchive unarchives an agent (n8n v3+).

```go
func (s *AgentsService) Unpublish(ctx context.Context, agentID string, opts ...CallOption) (*Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `opts ...CallOption`
- **Retornos:** `*Agent`, `*Response`, `error`

Unpublish unpublishes an agent (n8n v3+).

```go
func (s *AgentsService) Update(ctx context.Context, agentID string, in Agent, opts ...CallOption) (*Agent, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `in Agent`, `opts ...CallOption`
- **Retornos:** `*Agent`, `*Response`, `error`

Update replaces an existing agent definition (n8n v3+). Root Extra fields on
in are omitted because the OpenAPI write schema forbids additional properties.

#### `type AuditAdditionalOptions` (struct)

```go
type AuditAdditionalOptions struct {
	// DaysAbandonedWorkflow sets the inactivity threshold in days for flagging
	// abandoned workflows.
	DaysAbandonedWorkflow *int `json:"daysAbandonedWorkflow,omitempty"`
	// Categories limits the audit report to the specified categories.
	Categories []AuditCategory `json:"categories,omitempty"`
}
```

AuditAdditionalOptions configures which categories and abandonment threshold
are included in [AuditRequest].

**Campos:**

- `DaysAbandonedWorkflow` (`*int`) — tag ``json:"daysAbandonedWorkflow,omitempty"``: DaysAbandonedWorkflow sets the inactivity threshold in days for flagging
- `Categories` (`[]AuditCategory`) — tag ``json:"categories,omitempty"``: Categories limits the audit report to the specified categories.

#### `type AuditCategory` (named)

```go
type AuditCategory string
```

AuditCategory identifies a security audit report category.

#### `type AuditReport` (struct)

```go
type AuditReport struct {
	// CredentialsRiskReport holds findings for the credentials category.
	CredentialsRiskReport *AuditRiskReport `json:"Credentials Risk Report,omitempty"`
	// DatabaseRiskReport holds findings for the database category.
	DatabaseRiskReport *AuditRiskReport `json:"Database Risk Report,omitempty"`
	// FilesystemRiskReport holds findings for the filesystem category.
	FilesystemRiskReport *AuditRiskReport `json:"Filesystem Risk Report,omitempty"`
	// InstanceRiskReport holds findings for the instance category.
	InstanceRiskReport *AuditRiskReport `json:"Instance Risk Report,omitempty"`
	// NodesRiskReport holds findings for the nodes category.
	NodesRiskReport *AuditRiskReport `json:"Nodes Risk Report,omitempty"`
}
```

AuditReport is the security audit report returned by [AuditService.Generate].

**Campos:**

- `CredentialsRiskReport` (`*AuditRiskReport`) — tag ``json:"Credentials Risk Report,omitempty"``: CredentialsRiskReport holds findings for the credentials category.
- `DatabaseRiskReport` (`*AuditRiskReport`) — tag ``json:"Database Risk Report,omitempty"``: DatabaseRiskReport holds findings for the database category.
- `FilesystemRiskReport` (`*AuditRiskReport`) — tag ``json:"Filesystem Risk Report,omitempty"``: FilesystemRiskReport holds findings for the filesystem category.
- `InstanceRiskReport` (`*AuditRiskReport`) — tag ``json:"Instance Risk Report,omitempty"``: InstanceRiskReport holds findings for the instance category.
- `NodesRiskReport` (`*AuditRiskReport`) — tag ``json:"Nodes Risk Report,omitempty"``: NodesRiskReport holds findings for the nodes category.

**Métodos:**

```go
func (r *AuditReport) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an audit report object, an empty JSON array (returned
when no risks are found), or JSON null.

#### `type AuditRequest` (struct)

```go
type AuditRequest struct {
	// AdditionalOptions configures audit parameters.
	AdditionalOptions *AuditAdditionalOptions `json:"additionalOptions,omitempty"`
}
```

AuditRequest holds parameters for [AuditService.Generate].

**Campos:**

- `AdditionalOptions` (`*AuditAdditionalOptions`) — tag ``json:"additionalOptions,omitempty"``: AdditionalOptions configures audit parameters.

#### `type AuditRiskLocation` (struct)

```go
type AuditRiskLocation struct {
	// Kind is the location type ("node", "credential", "community", or "custom").
	Kind string `json:"kind"`
	// ID is the credential identifier when Kind is "credential".
	ID string `json:"id,omitempty"`
	// Name is the credential name when Kind is "credential".
	Name string `json:"name,omitempty"`
	// WorkflowID is the workflow identifier when Kind is "node".
	WorkflowID string `json:"workflowId,omitempty"`
	// WorkflowName is the workflow name when Kind is "node".
	WorkflowName string `json:"workflowName,omitempty"`
	// NodeID is the node identifier when Kind is "node".
	NodeID string `json:"nodeId,omitempty"`
	// NodeName is the node display name when Kind is "node".
	NodeName string `json:"nodeName,omitempty"`
	// NodeType is the node type when Kind is "node", "community", or "custom".
	NodeType string `json:"nodeType,omitempty"`
	// PackageURL is the package URL when Kind is "community".
	PackageURL string `json:"packageUrl,omitempty"`
	// FilePath is the file path when Kind is "custom".
	FilePath string `json:"filePath,omitempty"`
}
```

AuditRiskLocation describes a specific resource flagged by a security audit.
The Kind field distinguishes between "node", "credential", "community", and
"custom" locations.

**Campos:**

- `Kind` (`string`) — tag ``json:"kind"``: Kind is the location type ("node", "credential", "community", or "custom").
- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the credential identifier when Kind is "credential".
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the credential name when Kind is "credential".
- `WorkflowID` (`string`) — tag ``json:"workflowId,omitempty"``: WorkflowID is the workflow identifier when Kind is "node".
- `WorkflowName` (`string`) — tag ``json:"workflowName,omitempty"``: WorkflowName is the workflow name when Kind is "node".
- `NodeID` (`string`) — tag ``json:"nodeId,omitempty"``: NodeID is the node identifier when Kind is "node".
- `NodeName` (`string`) — tag ``json:"nodeName,omitempty"``: NodeName is the node display name when Kind is "node".
- `NodeType` (`string`) — tag ``json:"nodeType,omitempty"``: NodeType is the node type when Kind is "node", "community", or "custom".
- `PackageURL` (`string`) — tag ``json:"packageUrl,omitempty"``: PackageURL is the package URL when Kind is "community".
- `FilePath` (`string`) — tag ``json:"filePath,omitempty"``: FilePath is the file path when Kind is "custom".

#### `type AuditRiskReport` (struct)

```go
type AuditRiskReport struct {
	// Risk is the category identifier ("credentials", "database", "nodes", "filesystem", "instance").
	Risk AuditCategory `json:"risk"`
	// Sections lists individual audit findings in this category.
	Sections []AuditSection `json:"sections"`
}
```

AuditRiskReport groups audit sections for a single risk category.

**Campos:**

- `Risk` (`AuditCategory`) — tag ``json:"risk"``: Risk is the category identifier ("credentials", "database", "nodes", "filesystem", "instance").
- `Sections` (`[]AuditSection`) — tag ``json:"sections"``: Sections lists individual audit findings in this category.

#### `type AuditSection` (struct)

```go
type AuditSection struct {
	// Title is the short heading of the finding.
	Title string `json:"title"`
	// Description explains the finding.
	Description string `json:"description"`
	// Recommendation provides remediation guidance.
	Recommendation string `json:"recommendation,omitempty"`
	// Location holds the affected nodes, credentials, community nodes, or custom nodes.
	Location []AuditRiskLocation `json:"location,omitempty"`
	// NextVersions lists newer n8n versions containing fixes when relevant.
	NextVersions []AuditVersion `json:"nextVersions,omitempty"`
	// Settings holds relevant instance settings when reported by the audit.
	Settings json.RawMessage `json:"settings,omitempty"`
}
```

AuditSection describes one finding within an [AuditRiskReport].

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the short heading of the finding.
- `Description` (`string`) — tag ``json:"description"``: Description explains the finding.
- `Recommendation` (`string`) — tag ``json:"recommendation,omitempty"``: Recommendation provides remediation guidance.
- `Location` (`[]AuditRiskLocation`) — tag ``json:"location,omitempty"``: Location holds the affected nodes, credentials, community nodes, or custom nodes.
- `NextVersions` (`[]AuditVersion`) — tag ``json:"nextVersions,omitempty"``: NextVersions lists newer n8n versions containing fixes when relevant.
- `Settings` (`json.RawMessage`) — tag ``json:"settings,omitempty"``: Settings holds relevant instance settings when reported by the audit.

#### `type AuditService` (struct)

```go
type AuditService struct {
	// client is the owning SDK client.
	client *Client
}
```

AuditService provides security audit report generation for the n8n instance.

**Métodos:**

```go
func (s *AuditService) Generate(ctx context.Context, in *AuditRequest, opts ...CallOption) (*AuditReport, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in *AuditRequest`, `opts ...CallOption`
- **Retornos:** `*AuditReport`, `*Response`, `error`

Generate runs a security audit on the n8n instance and returns the risk
report.

#### `type AuditVersion` (struct)

```go
type AuditVersion struct {
	// Name is the version tag or string.
	Name string `json:"name"`
	// Description summarizes the release.
	Description string `json:"description,omitempty"`
	// DocumentationURL links to the release notes.
	DocumentationURL string `json:"documentationUrl,omitempty"`
	// HasBreakingChange reports whether the version introduces breaking changes.
	HasBreakingChange bool `json:"hasBreakingChange,omitempty"`
	// HasSecurityFix reports whether the version includes a security fix.
	HasSecurityFix *bool `json:"hasSecurityFix,omitempty"`
	// HasSecurityIssue reports whether the version has a known security issue.
	HasSecurityIssue *bool `json:"hasSecurityIssue,omitempty"`
	// SecurityIssueFixVersion names the version that fixes a known security issue.
	SecurityIssueFixVersion string `json:"securityIssueFixVersion,omitempty"`
	// Nodes holds node-specific release details, if any.
	Nodes []json.RawMessage `json:"nodes,omitempty"`
	// CreatedAt is the release creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
}
```

AuditVersion describes an upcoming n8n version listed in an audit finding.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the version tag or string.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description summarizes the release.
- `DocumentationURL` (`string`) — tag ``json:"documentationUrl,omitempty"``: DocumentationURL links to the release notes.
- `HasBreakingChange` (`bool`) — tag ``json:"hasBreakingChange,omitempty"``: HasBreakingChange reports whether the version introduces breaking changes.
- `HasSecurityFix` (`*bool`) — tag ``json:"hasSecurityFix,omitempty"``: HasSecurityFix reports whether the version includes a security fix.
- `HasSecurityIssue` (`*bool`) — tag ``json:"hasSecurityIssue,omitempty"``: HasSecurityIssue reports whether the version has a known security issue.
- `SecurityIssueFixVersion` (`string`) — tag ``json:"securityIssueFixVersion,omitempty"``: SecurityIssueFixVersion names the version that fixes a known security issue.
- `Nodes` (`[]json.RawMessage`) — tag ``json:"nodes,omitempty"``: Nodes holds node-specific release details, if any.
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the release creation timestamp string.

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
func APIKeyAuth(key Secret) Authenticator
```

- **Parâmetros:** `key Secret`
- **Retornos:** `Authenticator`

APIKeyAuth returns an [Authenticator] that sends key in the X-N8N-API-KEY
header required by the n8n Public API.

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

#### `type BoolOrDefault` (struct)

```go
type BoolOrDefault struct {
	// Bool holds the boolean value when IsDefault is false and Set is true.
	Bool bool
	// Default holds the raw string value (such as "DEFAULT") when IsDefault is true.
	Default string
	// IsDefault reports whether the value is a string rather than a boolean.
	IsDefault bool
	// Set reports whether a non-null value was provided.
	Set bool
}
```

BoolOrDefault represents an n8n workflow setting that accepts either a
boolean value or the string "DEFAULT" (or JSON null).

**Campos:**

- `Bool` (`bool`): Bool holds the boolean value when IsDefault is false and Set is true.
- `Default` (`string`): Default holds the raw string value (such as "DEFAULT") when IsDefault is true.
- `IsDefault` (`bool`): IsDefault reports whether the value is a string rather than a boolean.
- `Set` (`bool`): Set reports whether a non-null value was provided.

**Construtores:**

```go
func BoolValue(v bool) BoolOrDefault
```

- **Parâmetros:** `v bool`
- **Retornos:** `BoolOrDefault`

BoolValue returns a [BoolOrDefault] holding a concrete boolean.

```go
func DefaultSettingValue(v string) BoolOrDefault
```

- **Parâmetros:** `v string`
- **Retornos:** `BoolOrDefault`

DefaultSettingValue returns a [BoolOrDefault] holding a string sentinel such
as "DEFAULT".

**Métodos:**

```go
func (b BoolOrDefault) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether b is unset, allowing omitzero to omit it from JSON.

```go
func (b BoolOrDefault) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes b as a JSON string when IsDefault is true, a JSON
boolean when Set is true, or JSON null when unset.

```go
func (b *BoolOrDefault) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON boolean, string, or null into b.

#### `type CallOption` (named)

```go
type CallOption func(*callConfig) error
```

CallOption configures a single API call.

**Construtores:**

```go
func WithIdempotencyKey(key string) CallOption
```

- **Parâmetros:** `key string`
- **Retornos:** `CallOption`

WithIdempotencyKey attaches an Idempotency-Key header to a Public API POST
call that declares Idempotency-Key support in the n8n OpenAPI contract. The
key must be 1 to 128 visible ASCII characters (bytes 0x21 through 0x7E),
matching the n8n server validation rule. Passing WithIdempotencyKey to an
operation that does not support it returns [ErrIdempotencyKeyUnsupported]
before any HTTP request is sent.

```go
func WithPublishIfActive(publish bool) CallOption
```

- **Parâmetros:** `publish bool`
- **Retornos:** `CallOption`

WithPublishIfActive sets the publishIfActive query parameter on
[WorkflowsService.Update]. Pass false to save a draft without republishing
an active workflow.

#### `type Client` (struct)

```go
type Client struct {
	// Workflows provides operations on workflows, publication, versions, tags,
	// dependencies, and evaluation test runs.
	Workflows *WorkflowsService
	// Executions provides operations on workflow executions and execution tags.
	Executions *ExecutionsService
	// Credentials provides operations on credentials, schemas, connectivity
	// tests, transfers, and dependencies.
	Credentials *CredentialsService
	// DataTables provides operations on data tables, columns, and rows.
	DataTables *DataTablesService
	// Users provides operations on users and instance roles.
	Users *UsersService
	// Projects provides operations on projects, project members, and folders.
	Projects *ProjectsService
	// Tags provides operations on workflow and execution tags.
	Tags *TagsService
	// Variables provides operations on instance and project variables (Enterprise).
	Variables *VariablesService
	// Audit provides security audit report generation.
	Audit *AuditService
	// SourceControl provides Git source control status, pull, and push (Enterprise).
	SourceControl *SourceControlService
	// CommunityPackages provides operations on installed community node packages.
	CommunityPackages *CommunityPackagesService
	// Packages provides n8n package export and import operations.
	Packages *PackagesService
	// Insights provides instance insights summary and capability discovery.
	Insights *InsightsService
	// Agents provides operations on n8n Agents, versions, and executions (v3+).
	Agents *AgentsService
	// Skills provides operations on n8n Skills (v3+).
	Skills *SkillsService
	// AIPreferences provides operations on AI preferences.
	AIPreferences *AIPreferencesService
	// ExecutionLimits provides operations on execution limits and policies (v3+, Enterprise).
	ExecutionLimits *ExecutionLimitsService
	// Promotions provides operations on environment promotions, providers, and reviews (Enterprise).
	Promotions *PromotionsService
	// Policies provides operations on node type and credential type governance policies (Enterprise).
	Policies *PoliciesService
	// Settings provides operations on rate limits, security policy, LDAP, OTel,
	// SSO (OIDC/SAML), and log streaming (mostly Enterprise).
	Settings *SettingsService
	// Roles provides operations on custom roles and role mapping rules (Enterprise).
	Roles *RolesService
	// Webhooks provides outbound calls to production (/webhook/...), test
	// (/webhook-test/...), and waiting (/webhook-waiting/...) webhooks.
	// Webhook requests never send the Public API key.
	Webhooks *WebhooksService

	// instanceBaseURL is the validated instance root URL (preserving any subpath,
	// without /api/v1).
	instanceBaseURL *url.URL
	// baseURL is the Public API base URL (<instanceBaseURL>/api/v1).
	baseURL *url.URL
	// webhookBaseURL is the validated base URL used for webhook calls.
	webhookBaseURL *url.URL
	// webhookPath is the path prefix for production webhooks (default "webhook").
	webhookPath string
	// webhookTestPath is the path prefix for test webhooks (default "webhook-test").
	webhookTestPath string
	// webhookWaitingPath is the path prefix for waiting webhooks (default "webhook-waiting").
	webhookWaitingPath string
	// httpClient is a private copy of the HTTP client with safe redirect rules.
	httpClient *http.Client
	// auth applies Public API authentication to each outgoing Public API request.
	auth Authenticator
	// timeout is the per-attempt timeout enforced via request context.
	timeout time.Duration
	// userAgent is sent in the User-Agent header on every request.
	userAgent string
	// headers holds extra static headers sent on every Public API request.
	headers http.Header
	// retry controls automatic retries for transient Public API failures.
	retry RetryPolicy
	// logger receives Debug-level request logs when non-nil.
	logger *slog.Logger
	// maxResponseBytes limits the bytes read from any response body.
	maxResponseBytes int64
	// now supplies the current time for logging and Retry-After calculations.
	now func() time.Time
}
```

Client is a safe-for-concurrent-use HTTP client for the n8n Public API
(/api/v1) and n8n Webhooks (/webhook, /webhook-test, /webhook-waiting).

**Campos:**

- `Workflows` (`*WorkflowsService`): Workflows provides operations on workflows, publication, versions, tags,
- `Executions` (`*ExecutionsService`): Executions provides operations on workflow executions and execution tags.
- `Credentials` (`*CredentialsService`): Credentials provides operations on credentials, schemas, connectivity
- `DataTables` (`*DataTablesService`): DataTables provides operations on data tables, columns, and rows.
- `Users` (`*UsersService`): Users provides operations on users and instance roles.
- `Projects` (`*ProjectsService`): Projects provides operations on projects, project members, and folders.
- `Tags` (`*TagsService`): Tags provides operations on workflow and execution tags.
- `Variables` (`*VariablesService`): Variables provides operations on instance and project variables (Enterprise).
- `Audit` (`*AuditService`): Audit provides security audit report generation.
- `SourceControl` (`*SourceControlService`): SourceControl provides Git source control status, pull, and push (Enterprise).
- `CommunityPackages` (`*CommunityPackagesService`): CommunityPackages provides operations on installed community node packages.
- `Packages` (`*PackagesService`): Packages provides n8n package export and import operations.
- `Insights` (`*InsightsService`): Insights provides instance insights summary and capability discovery.
- `Agents` (`*AgentsService`): Agents provides operations on n8n Agents, versions, and executions (v3+).
- `Skills` (`*SkillsService`): Skills provides operations on n8n Skills (v3+).
- `AIPreferences` (`*AIPreferencesService`): AIPreferences provides operations on AI preferences.
- `ExecutionLimits` (`*ExecutionLimitsService`): ExecutionLimits provides operations on execution limits and policies (v3+, Enterprise).
- `Promotions` (`*PromotionsService`): Promotions provides operations on environment promotions, providers, and reviews (Enterprise).
- `Policies` (`*PoliciesService`): Policies provides operations on node type and credential type governance policies (Enterprise).
- `Settings` (`*SettingsService`): Settings provides operations on rate limits, security policy, LDAP, OTel,
- `Roles` (`*RolesService`): Roles provides operations on custom roles and role mapping rules (Enterprise).
- `Webhooks` (`*WebhooksService`): Webhooks provides outbound calls to production (/webhook/...), test

**Construtores:**

```go
func NewClient(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a new [Client] configured with opts. Callers must supply
the instance URL via [WithBaseURL]; [NewClient] returns [ErrMissingBaseURL]
when none is provided. It never mutates any [*http.Client] supplied via
[WithHTTPClient] and never uses [http.DefaultClient].

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv constructs a [Client] configured from N8N_BASE_URL,
N8N_API_KEY, N8N_WEBHOOK_URL, and N8N_TIMEOUT. Explicit [Option] values
passed in opts take precedence over environment variables. It returns
[ErrMissingBaseURL] if no instance URL is configured, or
[ErrMissingCredentials] if no Public API authentication is configured.

#### `type CommunityPackage` (struct)

```go
type CommunityPackage struct {
	// PackageName is the npm package name.
	PackageName string `json:"packageName"`
	// InstalledVersion is the currently installed semver version.
	InstalledVersion string `json:"installedVersion"`
	// AuthorName is the package author's name.
	AuthorName string `json:"authorName,omitempty"`
	// AuthorEmail is the package author's email address.
	AuthorEmail string `json:"authorEmail,omitempty"`
	// FailedLoading reports whether the package failed to load.
	FailedLoading bool `json:"failedLoading,omitempty"`
	// InstalledNodes lists the nodes provided by the package.
	InstalledNodes []CommunityPackageNode `json:"installedNodes,omitempty"`
	// UpdateAvailable holds the newer version string when an update exists.
	UpdateAvailable string `json:"updateAvailable,omitempty"`
	// PolicyRestrictions holds any governance policy restrictions on install.
	PolicyRestrictions *CommunityPackagePolicyRestrictions `json:"policyRestrictions,omitempty"`
	// CreatedAt is the installation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CommunityPackage represents an installed n8n community node package.

**Campos:**

- `PackageName` (`string`) — tag ``json:"packageName"``: PackageName is the npm package name.
- `InstalledVersion` (`string`) — tag ``json:"installedVersion"``: InstalledVersion is the currently installed semver version.
- `AuthorName` (`string`) — tag ``json:"authorName,omitempty"``: AuthorName is the package author's name.
- `AuthorEmail` (`string`) — tag ``json:"authorEmail,omitempty"``: AuthorEmail is the package author's email address.
- `FailedLoading` (`bool`) — tag ``json:"failedLoading,omitempty"``: FailedLoading reports whether the package failed to load.
- `InstalledNodes` (`[]CommunityPackageNode`) — tag ``json:"installedNodes,omitempty"``: InstalledNodes lists the nodes provided by the package.
- `UpdateAvailable` (`string`) — tag ``json:"updateAvailable,omitempty"``: UpdateAvailable holds the newer version string when an update exists.
- `PolicyRestrictions` (`*CommunityPackagePolicyRestrictions`) — tag ``json:"policyRestrictions,omitempty"``: PolicyRestrictions holds any governance policy restrictions on install.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the installation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p CommunityPackage) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [CommunityPackage] including any unknown fields preserved in Extra.

```go
func (p *CommunityPackage) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [CommunityPackage] and preserves unknown fields in Extra.

#### `type CommunityPackageInstallRequest` (struct)

```go
type CommunityPackageInstallRequest struct {
	// Name is the npm package name to install.
	Name string `json:"name"`
	// Version is the optional semver version to install.
	Version string `json:"version,omitempty"`
}
```

CommunityPackageInstallRequest holds parameters for
[CommunityPackagesService.Install].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the npm package name to install.
- `Version` (`string`) — tag ``json:"version,omitempty"``: Version is the optional semver version to install.

#### `type CommunityPackageNode` (struct)

```go
type CommunityPackageNode struct {
	// Name is the node display name.
	Name string `json:"name"`
	// Type is the node type identifier.
	Type string `json:"type"`
	// LatestVersion is the latest version number of the node.
	LatestVersion float64 `json:"latestVersion"`
}
```

CommunityPackageNode describes a node provided by an installed
[CommunityPackage].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the node display name.
- `Type` (`string`) — tag ``json:"type"``: Type is the node type identifier.
- `LatestVersion` (`float64`) — tag ``json:"latestVersion"``: LatestVersion is the latest version number of the node.

#### `type CommunityPackageNodeRestriction` (struct)

```go
type CommunityPackageNodeRestriction struct {
	// Type is the restricted node type identifier.
	Type string `json:"type"`
	// BlockedOn indicates where the node is blocked ("instance" or "projects").
	BlockedOn string `json:"blockedOn"`
	// OptInAvailable reports whether an opt-in override is available.
	OptInAvailable bool `json:"optInAvailable"`
}
```

CommunityPackageNodeRestriction describes a policy restriction affecting a
node type in a newly installed community package.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the restricted node type identifier.
- `BlockedOn` (`string`) — tag ``json:"blockedOn"``: BlockedOn indicates where the node is blocked ("instance" or "projects").
- `OptInAvailable` (`bool`) — tag ``json:"optInAvailable"``: OptInAvailable reports whether an opt-in override is available.

#### `type CommunityPackagePolicyRestrictions` (struct)

```go
type CommunityPackagePolicyRestrictions struct {
	// NodeTypes lists restricted node types in the package.
	NodeTypes []CommunityPackageNodeRestriction `json:"nodeTypes,omitempty"`
}
```

CommunityPackagePolicyRestrictions holds policy restrictions reported when
installing a community package.

**Campos:**

- `NodeTypes` (`[]CommunityPackageNodeRestriction`) — tag ``json:"nodeTypes,omitempty"``: NodeTypes lists restricted node types in the package.

#### `type CommunityPackageUpdateRequest` (struct)

```go
type CommunityPackageUpdateRequest struct {
	// Version is the target semver version to update to.
	Version string `json:"version,omitempty"`
}
```

CommunityPackageUpdateRequest holds parameters for
[CommunityPackagesService.Update].

**Campos:**

- `Version` (`string`) — tag ``json:"version,omitempty"``: Version is the target semver version to update to.

#### `type CommunityPackagesService` (struct)

```go
type CommunityPackagesService struct {
	// client is the owning SDK client.
	client *Client
}
```

CommunityPackagesService provides operations for listing, installing,
updating, and uninstalling n8n community node packages.

**Métodos:**

```go
func (s *CommunityPackagesService) Install(ctx context.Context, in CommunityPackageInstallRequest, opts ...CallOption) (*CommunityPackage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CommunityPackageInstallRequest`, `opts ...CallOption`
- **Retornos:** `*CommunityPackage`, `*Response`, `error`

Install installs a community node package on the n8n instance.

```go
func (s *CommunityPackagesService) List(ctx context.Context) ([]CommunityPackage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]CommunityPackage`, `*Response`, `error`

List returns all installed community packages.

```go
func (s *CommunityPackagesService) Uninstall(ctx context.Context, name string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Uninstall removes an installed community node package by name. This operation
deletes installed code and is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *CommunityPackagesService) Update(ctx context.Context, name string, in *CommunityPackageUpdateRequest, opts ...CallOption) (*CommunityPackage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `in *CommunityPackageUpdateRequest`, `opts ...CallOption`
- **Retornos:** `*CommunityPackage`, `*Response`, `error`

Update updates an installed community node package by name.

#### `type ContentImportPolicyCheckError` (struct)

```go
type ContentImportPolicyCheckError struct {
	// CheckID identifies the failed policy check.
	CheckID string `json:"checkId"`
	// CorrelationID correlates the check error with server logs.
	CorrelationID string `json:"correlationId,omitempty"`
}
```

ContentImportPolicyCheckError represents a policy check error encountered
during source control pull or push.

**Campos:**

- `CheckID` (`string`) — tag ``json:"checkId"``: CheckID identifies the failed policy check.
- `CorrelationID` (`string`) — tag ``json:"correlationId,omitempty"``: CorrelationID correlates the check error with server logs.

#### `type ContentImportPolicyResult` (struct)

```go
type ContentImportPolicyResult struct {
	// CheckErrors holds policy evaluation errors.
	CheckErrors []ContentImportPolicyCheckError `json:"checkErrors,omitempty"`
	// Violations holds policy violations.
	Violations []ContentImportPolicyViolation `json:"violations,omitempty"`
}
```

ContentImportPolicyResult groups policy check errors and violations.

**Campos:**

- `CheckErrors` (`[]ContentImportPolicyCheckError`) — tag ``json:"checkErrors,omitempty"``: CheckErrors holds policy evaluation errors.
- `Violations` (`[]ContentImportPolicyViolation`) — tag ``json:"violations,omitempty"``: Violations holds policy violations.

#### `type ContentImportPolicyViolation` (struct)

```go
type ContentImportPolicyViolation struct {
	// CheckID identifies the policy check.
	CheckID string `json:"checkId,omitempty"`
	// Kind is the violation category.
	Kind string `json:"kind,omitempty"`
	// Limit is the policy limit value when applicable.
	Limit float64 `json:"limit,omitempty"`
	// MatchedRuleID is the identifier of the matched policy rule.
	MatchedRuleID string `json:"matchedRuleId,omitempty"`
	// Message describes the policy violation.
	Message string `json:"message,omitempty"`
	// OptInAvailable reports whether an opt-in override is available.
	OptInAvailable bool `json:"optInAvailable,omitempty"`
	// PolicyID is the governing policy identifier.
	PolicyID string `json:"policyId,omitempty"`
	// PolicyName is the governing policy display name.
	PolicyName string `json:"policyName,omitempty"`
	// ProjectID is the affected project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// ResetsAt is the quota reset timestamp string, if applicable.
	ResetsAt string `json:"resetsAt,omitempty"`
	// Scope is the policy scope.
	Scope string `json:"scope,omitempty"`
	// Subject identifies the violating resource or type.
	Subject string `json:"subject,omitempty"`
	// SubjectType is the kind of subject.
	SubjectType string `json:"subjectType,omitempty"`
	// Usage is the current usage count when applicable.
	Usage float64 `json:"usage,omitempty"`
}
```

ContentImportPolicyViolation represents a single governance policy violation
encountered during source control or package import.

**Campos:**

- `CheckID` (`string`) — tag ``json:"checkId,omitempty"``: CheckID identifies the policy check.
- `Kind` (`string`) — tag ``json:"kind,omitempty"``: Kind is the violation category.
- `Limit` (`float64`) — tag ``json:"limit,omitempty"``: Limit is the policy limit value when applicable.
- `MatchedRuleID` (`string`) — tag ``json:"matchedRuleId,omitempty"``: MatchedRuleID is the identifier of the matched policy rule.
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message describes the policy violation.
- `OptInAvailable` (`bool`) — tag ``json:"optInAvailable,omitempty"``: OptInAvailable reports whether an opt-in override is available.
- `PolicyID` (`string`) — tag ``json:"policyId,omitempty"``: PolicyID is the governing policy identifier.
- `PolicyName` (`string`) — tag ``json:"policyName,omitempty"``: PolicyName is the governing policy display name.
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID is the affected project identifier.
- `ResetsAt` (`string`) — tag ``json:"resetsAt,omitempty"``: ResetsAt is the quota reset timestamp string, if applicable.
- `Scope` (`string`) — tag ``json:"scope,omitempty"``: Scope is the policy scope.
- `Subject` (`string`) — tag ``json:"subject,omitempty"``: Subject identifies the violating resource or type.
- `SubjectType` (`string`) — tag ``json:"subjectType,omitempty"``: SubjectType is the kind of subject.
- `Usage` (`float64`) — tag ``json:"usage,omitempty"``: Usage is the current usage count when applicable.

#### `type CreatedUser` (struct)

```go
type CreatedUser struct {
	// ID is the unique user identifier.
	ID string `json:"id"`
	// Email is the user email address.
	Email string `json:"email"`
	// Role is the assigned role slug.
	Role string `json:"role"`
	// EmailSent reports whether an invitation email was sent.
	EmailSent bool `json:"emailSent"`
	// InviteAcceptURL is the invitation link (treated as [Secret] because it
	// contains an invitation token).
	InviteAcceptURL Secret `json:"inviteAcceptUrl,omitzero"`
}
```

CreatedUser holds the newly created user details inside [UserCreateResult].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique user identifier.
- `Email` (`string`) — tag ``json:"email"``: Email is the user email address.
- `Role` (`string`) — tag ``json:"role"``: Role is the assigned role slug.
- `EmailSent` (`bool`) — tag ``json:"emailSent"``: EmailSent reports whether an invitation email was sent.
- `InviteAcceptURL` (`Secret`) — tag ``json:"inviteAcceptUrl,omitzero"``: InviteAcceptURL is the invitation link (treated as [Secret] because it

#### `type Credential` (struct)

```go
type Credential struct {
	// ID is the unique credential identifier.
	ID string `json:"id"`
	// Name is the credential display name.
	Name string `json:"name"`
	// Type is the n8n credential type name (for example, "httpHeaderAuth").
	Type string `json:"type"`
	// Description is the optional credential description.
	Description string `json:"description,omitempty"`
	// IsGlobal reports whether the credential is shared globally across projects.
	IsGlobal bool `json:"isGlobal,omitempty"`
	// IsManaged reports whether the credential is managed externally.
	IsManaged bool `json:"isManaged,omitempty"`
	// IsResolvable reports whether the credential uses dynamic resolution.
	IsResolvable bool `json:"isResolvable,omitempty"`
	// ResolvableAllowFallback reports whether fallback is allowed when resolving.
	ResolvableAllowFallback bool `json:"resolvableAllowFallback,omitempty"`
	// ResolverID is the dynamic credential resolver identifier, if any.
	ResolverID string `json:"resolverId,omitempty"`
	// UsageScope is the credential scope ("project" or "instance").
	UsageScope string `json:"usageScope,omitempty"`
	// Shared holds project sharing bindings when returned by list endpoints.
	Shared []SharedCredential `json:"shared,omitempty"`
	// CreatedAt is the timestamp when the credential was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the credential was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Credential represents credential metadata returned by the n8n Public API.
The API never returns raw secret values in credential responses.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique credential identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the credential display name.
- `Type` (`string`) — tag ``json:"type"``: Type is the n8n credential type name (for example, "httpHeaderAuth").
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional credential description.
- `IsGlobal` (`bool`) — tag ``json:"isGlobal,omitempty"``: IsGlobal reports whether the credential is shared globally across projects.
- `IsManaged` (`bool`) — tag ``json:"isManaged,omitempty"``: IsManaged reports whether the credential is managed externally.
- `IsResolvable` (`bool`) — tag ``json:"isResolvable,omitempty"``: IsResolvable reports whether the credential uses dynamic resolution.
- `ResolvableAllowFallback` (`bool`) — tag ``json:"resolvableAllowFallback,omitempty"``: ResolvableAllowFallback reports whether fallback is allowed when resolving.
- `ResolverID` (`string`) — tag ``json:"resolverId,omitempty"``: ResolverID is the dynamic credential resolver identifier, if any.
- `UsageScope` (`string`) — tag ``json:"usageScope,omitempty"``: UsageScope is the credential scope ("project" or "instance").
- `Shared` (`[]SharedCredential`) — tag ``json:"shared,omitempty"``: Shared holds project sharing bindings when returned by list endpoints.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the credential was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the credential was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields across round-trips.

**Métodos:**

```go
func (c Credential) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Credential] including any unknown fields in Extra.

```go
func (c *Credential) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Credential] while preserving unknown fields in Extra.

#### `type CredentialCreate` (struct)

```go
type CredentialCreate struct {
	// ID is an optional client-specified credential identifier.
	ID string `json:"id,omitempty"`
	// Name is the credential display name.
	Name string `json:"name"`
	// Type is the n8n credential type name.
	Type string `json:"type"`
	// Data holds the key-value fields required by the credential schema
	// (strings, [Secret] values, numbers, booleans, or nested objects).
	Data CredentialData `json:"data"`
	// Description is an optional description.
	Description Nullable[string] `json:"description,omitzero"`
	// ProjectID is the optional project identifier where the credential is created.
	ProjectID string `json:"projectId,omitempty"`
	// IsResolvable configures dynamic credential resolution when set.
	IsResolvable *bool `json:"isResolvable,omitempty"`
	// CreatedAt is read-only and omitted when creating a credential.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is read-only and omitted when creating a credential.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}
```

CredentialCreate holds parameters for [CredentialsService.Create].
Values in Data accept [Secret], string, numbers, booleans, slices, and nested
objects; all string and [Secret] values are redacted in logs, errors, and
direct serialization.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is an optional client-specified credential identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the credential display name.
- `Type` (`string`) — tag ``json:"type"``: Type is the n8n credential type name.
- `Data` (`CredentialData`) — tag ``json:"data"``: Data holds the key-value fields required by the credential schema
- `Description` (`Nullable[string]`) — tag ``json:"description,omitzero"``: Description is an optional description.
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID is the optional project identifier where the credential is created.
- `IsResolvable` (`*bool`) — tag ``json:"isResolvable,omitempty"``: IsResolvable configures dynamic credential resolution when set.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is read-only and omitted when creating a credential.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is read-only and omitted when creating a credential.

#### `type CredentialData` (named)

```go
type CredentialData map[string]any
```

CredentialData holds arbitrary key-value fields for an n8n credential.
Values may be [Secret], string, numbers (int, float64, [json.Number]),
booleans, slices, or nested maps/objects. All string and [Secret] values are
redacted in logs, formatted output, JSON marshaling, and API error
responses, while being revealed strictly when encoding an outgoing HTTPS
request body.

**Métodos:**

```go
func (d CredentialData) Format(f fmt.State, _ rune)
```

- **Parâmetros:** `f fmt.State`, `_ rune`

Format writes "[REDACTED]" for all fmt verbs (%v, %+v, %#v, %s, %q).

```go
func (d CredentialData) GoString() string
```

- **Retornos:** `string`

GoString returns "[REDACTED]" for %#v formatting.

```go
func (d CredentialData) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue returns a redacted [slog.Value] so structured logs never record
credential values.

```go
func (d CredentialData) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes d with every string and [Secret] value replaced by
"[REDACTED]" so accidental json.Marshal calls never leak credential secrets.

```go
func (d CredentialData) String() string
```

- **Retornos:** `string`

String returns "[REDACTED]" so printing a [CredentialData] map never leaks
sensitive values.

#### `type CredentialSchema` (struct)

```go
type CredentialSchema struct {
	// AdditionalProperties indicates whether unknown properties are allowed.
	AdditionalProperties bool `json:"additionalProperties"`
	// Type is the root JSON Schema type ("object").
	Type string `json:"type"`
	// Properties holds the JSON Schema definitions for each credential field.
	Properties json.RawMessage `json:"properties"`
	// Required lists the required credential field names.
	Required []string `json:"required"`
	// AllOf holds conditional schema rules, when present.
	AllOf []json.RawMessage `json:"allOf,omitempty"`
}
```

CredentialSchema describes the JSON Schema required to create a credential
of a given type.

**Campos:**

- `AdditionalProperties` (`bool`) — tag ``json:"additionalProperties"``: AdditionalProperties indicates whether unknown properties are allowed.
- `Type` (`string`) — tag ``json:"type"``: Type is the root JSON Schema type ("object").
- `Properties` (`json.RawMessage`) — tag ``json:"properties"``: Properties holds the JSON Schema definitions for each credential field.
- `Required` (`[]string`) — tag ``json:"required"``: Required lists the required credential field names.
- `AllOf` (`[]json.RawMessage`) — tag ``json:"allOf,omitempty"``: AllOf holds conditional schema rules, when present.

#### `type CredentialTestResult` (struct)

```go
type CredentialTestResult struct {
	// Status is the connectivity test outcome ("OK" or "Error").
	Status string `json:"status"`
	// Message describes the test outcome.
	Message string `json:"message"`
}
```

CredentialTestResult is returned by [CredentialsService.Test].

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the connectivity test outcome ("OK" or "Error").
- `Message` (`string`) — tag ``json:"message"``: Message describes the test outcome.

#### `type CredentialUpdate` (struct)

```go
type CredentialUpdate struct {
	// Name updates the credential display name.
	Name string `json:"name,omitempty"`
	// Type updates the credential type name.
	Type string `json:"type,omitempty"`
	// Data updates credential fields (strings, [Secret] values, numbers, booleans, or nested objects).
	Data CredentialData `json:"data,omitempty"`
	// Description updates or clears the credential description.
	Description Nullable[string] `json:"description,omitzero"`
	// IsGlobal updates whether the credential is shared globally.
	IsGlobal *bool `json:"isGlobal,omitempty"`
	// IsPartialData indicates that Data contains a partial update rather than
	// replacing all credential fields.
	IsPartialData *bool `json:"isPartialData,omitempty"`
	// IsResolvable updates dynamic credential resolution.
	IsResolvable *bool `json:"isResolvable,omitempty"`
}
```

CredentialUpdate holds parameters for [CredentialsService.Update].
Values in Data accept [Secret], string, numbers, booleans, slices, and nested
objects; all string and [Secret] values are redacted in logs, errors, and
direct serialization.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name updates the credential display name.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type updates the credential type name.
- `Data` (`CredentialData`) — tag ``json:"data,omitempty"``: Data updates credential fields (strings, [Secret] values, numbers, booleans, or nested objects).
- `Description` (`Nullable[string]`) — tag ``json:"description,omitzero"``: Description updates or clears the credential description.
- `IsGlobal` (`*bool`) — tag ``json:"isGlobal,omitempty"``: IsGlobal updates whether the credential is shared globally.
- `IsPartialData` (`*bool`) — tag ``json:"isPartialData,omitempty"``: IsPartialData indicates that Data contains a partial update rather than
- `IsResolvable` (`*bool`) — tag ``json:"isResolvable,omitempty"``: IsResolvable updates dynamic credential resolution.

#### `type CredentialsService` (struct)

```go
type CredentialsService struct {
	// client is the owning SDK client.
	client *Client
}
```

CredentialsService provides operations on n8n credentials, credential
schemas, connectivity tests, transfers, and dependencies.

**Métodos:**

```go
func (s *CredentialsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Credential, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Credential, error]`

All returns an iterator over all credentials.

```go
func (s *CredentialsService) Create(ctx context.Context, in CredentialCreate, opts ...CallOption) (*Credential, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in CredentialCreate`, `opts ...CallOption`
- **Retornos:** `*Credential`, `*Response`, `error`

Create creates a new credential. String and [Secret] values in in.Data are
transmitted over HTTPS and automatically redacted if echoed in an error
response. Read-only CreatedAt and UpdatedAt fields are omitted. Pass
[WithIdempotencyKey] to allow safe retries on transient failures.

```go
func (s *CredentialsService) Delete(ctx context.Context, credentialID string, opts ...CallOption) (*Credential, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `credentialID string`, `opts ...CallOption`
- **Retornos:** `*Credential`, `*Response`, `error`

Delete permanently deletes a credential. This operation deletes data and is
never retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *CredentialsService) Dependencies(ctx context.Context, credentialID string, opts ListOptions) (*DependencyList, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `credentialID string`, `opts ListOptions`
- **Retornos:** `*DependencyList`, `*Response`, `error`

Dependencies returns a page of resources that depend on a credential.

```go
func (s *CredentialsService) Get(ctx context.Context, credentialID string) (*Credential, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `credentialID string`
- **Retornos:** `*Credential`, `*Response`, `error`

Get retrieves credential metadata by ID.

```go
func (s *CredentialsService) List(ctx context.Context, opts ListOptions) (Page[Credential], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Credential]`, `*Response`, `error`

List returns a single page of credentials (without secret data).

```go
func (s *CredentialsService) Schema(ctx context.Context, credentialTypeName string) (*CredentialSchema, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `credentialTypeName string`
- **Retornos:** `*CredentialSchema`, `*Response`, `error`

Schema returns the JSON Schema required for credentialTypeName.

```go
func (s *CredentialsService) Test(ctx context.Context, credentialID string, opts ...CallOption) (*CredentialTestResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `credentialID string`, `opts ...CallOption`
- **Retornos:** `*CredentialTestResult`, `*Response`, `error`

Test tests connectivity of a stored credential.

```go
func (s *CredentialsService) Transfer(ctx context.Context, credentialID string, in TransferRequest, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `credentialID string`, `in TransferRequest`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Transfer transfers a credential to another project. Requires a paid n8n
Enterprise license.

```go
func (s *CredentialsService) Update(ctx context.Context, credentialID string, in CredentialUpdate, opts ...CallOption) (*Credential, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `credentialID string`, `in CredentialUpdate`, `opts ...CallOption`
- **Retornos:** `*Credential`, `*Response`, `error`

Update updates a credential by ID. Secret values in in.Data are transmitted
over HTTPS and automatically redacted if echoed in an error response.

#### `type DataTable` (struct)

```go
type DataTable struct {
	// ID is the unique data table identifier.
	ID string `json:"id"`
	// Name is the table display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// SizeBytes is the approximate storage size in bytes.
	SizeBytes int64 `json:"sizeBytes,omitempty"`
	// Columns holds the column definitions of the table.
	Columns []DataTableColumn `json:"columns,omitempty"`
	// CreatedAt is the timestamp when the table was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the table was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DataTable represents an n8n Data Table.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique data table identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the table display name.
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID is the owning project identifier.
- `SizeBytes` (`int64`) — tag ``json:"sizeBytes,omitempty"``: SizeBytes is the approximate storage size in bytes.
- `Columns` (`[]DataTableColumn`) — tag ``json:"columns,omitempty"``: Columns holds the column definitions of the table.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the table was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the table was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields across round-trips.

**Métodos:**

```go
func (d DataTable) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [DataTable] including any unknown fields in Extra.

```go
func (d *DataTable) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [DataTable] while preserving unknown fields in Extra.

#### `type DataTableClearResult` (struct)

```go
type DataTableClearResult struct {
	// DeletedCount is the number of rows removed from the table.
	DeletedCount int `json:"deletedCount"`
}
```

DataTableClearResult is returned by [DataTablesService.ClearRows].

**Campos:**

- `DeletedCount` (`int`) — tag ``json:"deletedCount"``: DeletedCount is the number of rows removed from the table.

#### `type DataTableColumn` (struct)

```go
type DataTableColumn struct {
	// ID is the unique column identifier.
	ID string `json:"id,omitempty"`
	// DataTableID is the owning data table identifier.
	DataTableID string `json:"dataTableId,omitempty"`
	// Name is the column name.
	Name string `json:"name"`
	// Type is the column data type ("string", "number", "boolean", "date").
	Type DataTableColumnType `json:"type"`
	// Index is the zero-based column display order.
	Index int `json:"index,omitempty"`
	// CSVColumnName maps a CSV source column name during CSV table creation.
	CSVColumnName string `json:"csvColumnName,omitempty"`
	// CreatedAt is the timestamp when the column was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the column was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DataTableColumn represents a column in an n8n Data Table.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique column identifier.
- `DataTableID` (`string`) — tag ``json:"dataTableId,omitempty"``: DataTableID is the owning data table identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the column name.
- `Type` (`DataTableColumnType`) — tag ``json:"type"``: Type is the column data type ("string", "number", "boolean", "date").
- `Index` (`int`) — tag ``json:"index,omitempty"``: Index is the zero-based column display order.
- `CSVColumnName` (`string`) — tag ``json:"csvColumnName,omitempty"``: CSVColumnName maps a CSV source column name during CSV table creation.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the column was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the column was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields across round-trips.

**Métodos:**

```go
func (c DataTableColumn) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [DataTableColumn] including any unknown fields in Extra.

```go
func (c *DataTableColumn) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [DataTableColumn] while preserving unknown fields in Extra.

#### `type DataTableColumnCreate` (struct)

```go
type DataTableColumnCreate struct {
	// Name is the column name.
	Name string `json:"name"`
	// Type is the column data type ("string", "number", "boolean", "date").
	Type DataTableColumnType `json:"type"`
	// Index is the optional zero-based column position.
	Index *int `json:"index,omitempty"`
}
```

DataTableColumnCreate holds parameters for [DataTablesService.CreateColumn].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the column name.
- `Type` (`DataTableColumnType`) — tag ``json:"type"``: Type is the column data type ("string", "number", "boolean", "date").
- `Index` (`*int`) — tag ``json:"index,omitempty"``: Index is the optional zero-based column position.

#### `type DataTableColumnType` (named)

```go
type DataTableColumnType string
```

DataTableColumnType identifies the data type of a Data Table column.

#### `type DataTableColumnUpdate` (struct)

```go
type DataTableColumnUpdate struct {
	// Name updates the column name.
	Name string `json:"name,omitempty"`
	// Index updates the zero-based column position.
	Index *int `json:"index,omitempty"`
}
```

DataTableColumnUpdate holds parameters for [DataTablesService.UpdateColumn].

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name updates the column name.
- `Index` (`*int`) — tag ``json:"index,omitempty"``: Index updates the zero-based column position.

#### `type DataTableCreate` (struct)

```go
type DataTableCreate struct {
	// Name is the name of the new data table.
	Name string `json:"name"`
	// Columns defines the initial columns of the table.
	Columns []DataTableColumn `json:"columns,omitempty"`
	// ProjectID optionally sets the owning project.
	ProjectID string `json:"projectId,omitempty"`
	// FileID optionally references an uploaded CSV file to populate the table.
	FileID string `json:"fileId,omitempty"`
	// HasHeaders indicates whether the CSV file referenced by FileID has a header row.
	HasHeaders *bool `json:"hasHeaders,omitempty"`
}
```

DataTableCreate holds parameters for [DataTablesService.Create].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the name of the new data table.
- `Columns` (`[]DataTableColumn`) — tag ``json:"columns,omitempty"``: Columns defines the initial columns of the table.
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID optionally sets the owning project.
- `FileID` (`string`) — tag ``json:"fileId,omitempty"``: FileID optionally references an uploaded CSV file to populate the table.
- `HasHeaders` (`*bool`) — tag ``json:"hasHeaders,omitempty"``: HasHeaders indicates whether the CSV file referenced by FileID has a header row.

#### `type DataTableListOptions` (struct)

```go
type DataTableListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Filter is an optional JSON-encoded filter string.
	Filter string
	// SortBy specifies the sort field and direction (for example, "name:asc").
	SortBy string
}
```

DataTableListOptions configures [DataTablesService.List] and
[DataTablesService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Filter` (`string`): Filter is an optional JSON-encoded filter string.
- `SortBy` (`string`): SortBy specifies the sort field and direction (for example, "name:asc").

#### `type DataTableRow` (struct)

```go
type DataTableRow struct {
	// ID is the auto-incrementing row identifier.
	ID int64 `json:"id,omitempty"`
	// CreatedAt is the row creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the row last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// DryRunState is set to "before" or "after" when dryRun is enabled.
	DryRunState string `json:"dryRunState,omitempty"`
	// Values holds the full JSON object including user-defined column values.
	Values map[string]any `json:"-"`
}
```

DataTableRow represents a single row in a Data Table. Standard metadata
fields (id, createdAt, updatedAt, dryRunState) are decoded into typed fields
and all user-defined column values are preserved in Values.

**Campos:**

- `ID` (`int64`) — tag ``json:"id,omitempty"``: ID is the auto-incrementing row identifier.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the row creation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the row last update timestamp.
- `DryRunState` (`string`) — tag ``json:"dryRunState,omitempty"``: DryRunState is set to "before" or "after" when dryRun is enabled.
- `Values` (`map[string]any`) — tag ``json:"-"``: Values holds the full JSON object including user-defined column values.

**Métodos:**

```go
func (r *DataTableRow) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a Data Table row object (or null) while preserving
user-defined column values in Values.

#### `type DataTableRowFilter` (struct)

```go
type DataTableRowFilter struct {
	// Type is the boolean combinator ("and" or "or").
	Type string `json:"type"`
	// Filters holds the list of column filter predicates.
	Filters []DataTableRowFilterCondition `json:"filters"`
}
```

DataTableRowFilter groups filter conditions with "and" or "or" logic.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the boolean combinator ("and" or "or").
- `Filters` (`[]DataTableRowFilterCondition`) — tag ``json:"filters"``: Filters holds the list of column filter predicates.

#### `type DataTableRowFilterCondition` (struct)

```go
type DataTableRowFilterCondition struct {
	// ColumnName is the column to test.
	ColumnName string `json:"columnName"`
	// Condition is the comparison operator (for example, "eq", "neq", "gt").
	Condition string `json:"condition"`
	// Value is the comparison value (string, number, boolean, or null).
	Value any `json:"value"`
}
```

DataTableRowFilterCondition defines a single predicate inside
[DataTableRowFilter].

**Campos:**

- `ColumnName` (`string`) — tag ``json:"columnName"``: ColumnName is the column to test.
- `Condition` (`string`) — tag ``json:"condition"``: Condition is the comparison operator (for example, "eq", "neq", "gt").
- `Value` (`any`) — tag ``json:"value"``: Value is the comparison value (string, number, boolean, or null).

#### `type DataTableRowsDeleteOptions` (struct)

```go
type DataTableRowsDeleteOptions struct {
	// Filter is the JSON-encoded filter selecting rows to delete.
	Filter string
	// ReturnData requests the deleted rows in the response when true.
	ReturnData *bool
	// DryRun previews deletions without removing rows when true.
	DryRun *bool
}
```

DataTableRowsDeleteOptions configures [DataTablesService.DeleteRows].

**Campos:**

- `Filter` (`string`): Filter is the JSON-encoded filter selecting rows to delete.
- `ReturnData` (`*bool`): ReturnData requests the deleted rows in the response when true.
- `DryRun` (`*bool`): DryRun previews deletions without removing rows when true.

#### `type DataTableRowsInsertRequest` (struct)

```go
type DataTableRowsInsertRequest struct {
	// Data holds the list of row objects to insert.
	Data []map[string]any `json:"data"`
	// ReturnType controls the response format ("all", "count", or "id").
	ReturnType string `json:"returnType,omitempty"`
}
```

DataTableRowsInsertRequest holds parameters for [DataTablesService.InsertRows].

**Campos:**

- `Data` (`[]map[string]any`) — tag ``json:"data"``: Data holds the list of row objects to insert.
- `ReturnType` (`string`) — tag ``json:"returnType,omitempty"``: ReturnType controls the response format ("all", "count", or "id").

#### `type DataTableRowsInsertResult` (struct)

```go
type DataTableRowsInsertResult struct {
	// Success is true when ReturnType is "count".
	Success bool `json:"success,omitempty"`
	// InsertedRows is the inserted row count when ReturnType is "count".
	InsertedRows int `json:"insertedRows,omitempty"`
	// Rows holds inserted rows (or row IDs) when ReturnType is "all" or "id".
	Rows []DataTableRow `json:"-"`
	// Raw preserves the raw JSON payload for custom decoding.
	Raw json.RawMessage `json:"-"`
}
```

DataTableRowsInsertResult holds the response from [DataTablesService.InsertRows],
which varies depending on ReturnType ("count", "id", or "all").

**Campos:**

- `Success` (`bool`) — tag ``json:"success,omitempty"``: Success is true when ReturnType is "count".
- `InsertedRows` (`int`) — tag ``json:"insertedRows,omitempty"``: InsertedRows is the inserted row count when ReturnType is "count".
- `Rows` (`[]DataTableRow`) — tag ``json:"-"``: Rows holds inserted rows (or row IDs) when ReturnType is "all" or "id".
- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw preserves the raw JSON payload for custom decoding.

**Métodos:**

```go
func (r *DataTableRowsInsertResult) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes any of the three insert response shapes (count object,
ID array, full row array) or JSON null.

#### `type DataTableRowsListOptions` (struct)

```go
type DataTableRowsListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Filter is an optional JSON-encoded filter expression.
	Filter string
	// SortBy specifies the sort column and direction.
	SortBy string
	// Search filters rows by substring search.
	Search string
}
```

DataTableRowsListOptions configures [DataTablesService.ListRows].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Filter` (`string`): Filter is an optional JSON-encoded filter expression.
- `SortBy` (`string`): SortBy specifies the sort column and direction.
- `Search` (`string`): Search filters rows by substring search.

#### `type DataTableRowsMutationRequest` (struct)

```go
type DataTableRowsMutationRequest struct {
	// Filter selects which rows to update or match for upsert.
	Filter DataTableRowFilter `json:"filter"`
	// Data holds the column values to set.
	Data map[string]any `json:"data"`
	// ReturnData requests the affected rows in the response when true.
	ReturnData *bool `json:"returnData,omitempty"`
	// DryRun previews changes without modifying rows when true.
	DryRun *bool `json:"dryRun,omitempty"`
}
```

DataTableRowsMutationRequest holds parameters for
[DataTablesService.UpdateRows] and [DataTablesService.UpsertRow].

**Campos:**

- `Filter` (`DataTableRowFilter`) — tag ``json:"filter"``: Filter selects which rows to update or match for upsert.
- `Data` (`map[string]any`) — tag ``json:"data"``: Data holds the column values to set.
- `ReturnData` (`*bool`) — tag ``json:"returnData,omitempty"``: ReturnData requests the affected rows in the response when true.
- `DryRun` (`*bool`) — tag ``json:"dryRun,omitempty"``: DryRun previews changes without modifying rows when true.

#### `type DataTableRowsMutationResult` (struct)

```go
type DataTableRowsMutationResult struct {
	// OK is set when the server returns a boolean status (returnData=false).
	OK bool `json:"-"`
	// Rows holds the affected or previewed rows when returnData or dryRun is true.
	Rows []DataTableRow `json:"-"`
	// Raw preserves the raw JSON response payload.
	Raw json.RawMessage `json:"-"`
}
```

DataTableRowsMutationResult holds the response from
[DataTablesService.UpdateRows], [DataTablesService.UpsertRow], and
[DataTablesService.DeleteRows], which may be a boolean or an array of rows.

**Campos:**

- `OK` (`bool`) — tag ``json:"-"``: OK is set when the server returns a boolean status (returnData=false).
- `Rows` (`[]DataTableRow`) — tag ``json:"-"``: Rows holds the affected or previewed rows when returnData or dryRun is true.
- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw preserves the raw JSON response payload.

**Métodos:**

```go
func (r *DataTableRowsMutationResult) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes either a JSON boolean, an array of rows, or JSON null.

#### `type DataTableUpdate` (struct)

```go
type DataTableUpdate struct {
	// Name is the new display name for the table.
	Name string `json:"name"`
}
```

DataTableUpdate holds parameters for [DataTablesService.Update].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the new display name for the table.

#### `type DataTablesService` (struct)

```go
type DataTablesService struct {
	// client is the owning SDK client.
	client *Client
}
```

DataTablesService provides operations on n8n Data Tables, columns, and rows.

**Métodos:**

```go
func (s *DataTablesService) All(ctx context.Context, opts DataTableListOptions) iter.Seq2[DataTable, error]
```

- **Parâmetros:** `ctx context.Context`, `opts DataTableListOptions`
- **Retornos:** `iter.Seq2[DataTable, error]`

All returns an iterator over all data tables matching opts.

```go
func (s *DataTablesService) ClearRows(ctx context.Context, dataTableID string, opts ...CallOption) (*DataTableClearResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `opts ...CallOption`
- **Retornos:** `*DataTableClearResult`, `*Response`, `error`

ClearRows permanently deletes all rows in a data table (truncates the table).
This operation deletes data and is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *DataTablesService) Create(ctx context.Context, in DataTableCreate, opts ...CallOption) (*DataTable, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in DataTableCreate`, `opts ...CallOption`
- **Retornos:** `*DataTable`, `*Response`, `error`

Create creates a new data table.

```go
func (s *DataTablesService) CreateColumn(ctx context.Context, dataTableID string, in DataTableColumnCreate, opts ...CallOption) (*DataTableColumn, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `in DataTableColumnCreate`, `opts ...CallOption`
- **Retornos:** `*DataTableColumn`, `*Response`, `error`

CreateColumn adds a column to a data table.

```go
func (s *DataTablesService) Delete(ctx context.Context, dataTableID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a data table and all of its rows. This operation
deletes data and is never retried automatically unless [WithIdempotencyKey]
is supplied.

```go
func (s *DataTablesService) DeleteColumn(ctx context.Context, dataTableID, columnID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `columnID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

DeleteColumn permanently removes a column and its stored values from a data
table. This operation deletes data and is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *DataTablesService) DeleteRows(ctx context.Context, dataTableID string, opts DataTableRowsDeleteOptions, callOpts ...CallOption) (*DataTableRowsMutationResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `opts DataTableRowsDeleteOptions`, `callOpts ...CallOption`
- **Retornos:** `*DataTableRowsMutationResult`, `*Response`, `error`

DeleteRows permanently deletes rows matching opts.Filter. This operation
deletes data and is never retried automatically unless [WithIdempotencyKey]
is supplied.

```go
func (s *DataTablesService) Dependencies(ctx context.Context, dataTableID string, opts ListOptions) (*DependencyList, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `opts ListOptions`
- **Retornos:** `*DependencyList`, `*Response`, `error`

Dependencies returns a page of workflows or resources that depend on a data
table.

```go
func (s *DataTablesService) Get(ctx context.Context, dataTableID string) (*DataTable, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`
- **Retornos:** `*DataTable`, `*Response`, `error`

Get retrieves a data table by ID.

```go
func (s *DataTablesService) InsertRows(ctx context.Context, dataTableID string, in DataTableRowsInsertRequest, opts ...CallOption) (*DataTableRowsInsertResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `in DataTableRowsInsertRequest`, `opts ...CallOption`
- **Retornos:** `*DataTableRowsInsertResult`, `*Response`, `error`

InsertRows inserts one or more rows into a data table.

```go
func (s *DataTablesService) List(ctx context.Context, opts DataTableListOptions) (Page[DataTable], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts DataTableListOptions`
- **Retornos:** `Page[DataTable]`, `*Response`, `error`

List returns a single page of data tables.

```go
func (s *DataTablesService) ListColumns(ctx context.Context, dataTableID string) ([]DataTableColumn, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`
- **Retornos:** `[]DataTableColumn`, `*Response`, `error`

ListColumns returns all columns of a data table.

```go
func (s *DataTablesService) ListRows(ctx context.Context, dataTableID string, opts DataTableRowsListOptions) (Page[DataTableRow], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `opts DataTableRowsListOptions`
- **Retornos:** `Page[DataTableRow]`, `*Response`, `error`

ListRows returns a page of rows from a data table.

```go
func (s *DataTablesService) Update(ctx context.Context, dataTableID string, in DataTableUpdate, opts ...CallOption) (*DataTable, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `in DataTableUpdate`, `opts ...CallOption`
- **Retornos:** `*DataTable`, `*Response`, `error`

Update renames a data table.

```go
func (s *DataTablesService) UpdateColumn(ctx context.Context, dataTableID, columnID string, in DataTableColumnUpdate, opts ...CallOption) (*DataTableColumn, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `columnID string`, `in DataTableColumnUpdate`, `opts ...CallOption`
- **Retornos:** `*DataTableColumn`, `*Response`, `error`

UpdateColumn updates a column in a data table.

```go
func (s *DataTablesService) UpdateRows(ctx context.Context, dataTableID string, in DataTableRowsMutationRequest, opts ...CallOption) (*DataTableRowsMutationResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `in DataTableRowsMutationRequest`, `opts ...CallOption`
- **Retornos:** `*DataTableRowsMutationResult`, `*Response`, `error`

UpdateRows updates rows matching in.Filter.

```go
func (s *DataTablesService) UpsertRow(ctx context.Context, dataTableID string, in DataTableRowsMutationRequest, opts ...CallOption) (*DataTableRowsMutationResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `dataTableID string`, `in DataTableRowsMutationRequest`, `opts ...CallOption`
- **Retornos:** `*DataTableRowsMutationResult`, `*Response`, `error`

UpsertRow inserts or updates rows matching in.Filter.

#### `type Dependency` (struct)

```go
type Dependency struct {
	// ID is the dependent resource identifier.
	ID string `json:"id"`
	// Name is the dependent resource name.
	Name string `json:"name"`
	// ProjectID is the identifier of the project owning the resource.
	ProjectID string `json:"projectId"`
	// Type is the dependency resource kind.
	Type DependencyType `json:"type"`
}
```

Dependency describes a resource that depends on or is depended upon by a
workflow, credential, or data table.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the dependent resource identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the dependent resource name.
- `ProjectID` (`string`) — tag ``json:"projectId"``: ProjectID is the identifier of the project owning the resource.
- `Type` (`DependencyType`) — tag ``json:"type"``: Type is the dependency resource kind.

#### `type DependencyList` (struct)

```go
type DependencyList struct {
	// Data holds the accessible dependency entries for this page.
	Data []Dependency `json:"data"`
	// InaccessibleCount is the count of dependencies the caller cannot access.
	InaccessibleCount int `json:"inaccessibleCount"`
	// NextCursor is the opaque pagination cursor for the next page, if any.
	NextCursor string `json:"nextCursor,omitempty"`
}
```

DependencyList is the paginated response returned by dependency endpoints.

**Campos:**

- `Data` (`[]Dependency`) — tag ``json:"data"``: Data holds the accessible dependency entries for this page.
- `InaccessibleCount` (`int`) — tag ``json:"inaccessibleCount"``: InaccessibleCount is the count of dependencies the caller cannot access.
- `NextCursor` (`string`) — tag ``json:"nextCursor,omitempty"``: NextCursor is the opaque pagination cursor for the next page, if any.

#### `type DependencyType` (named)

```go
type DependencyType string
```

DependencyType identifies the resource type of a dependency entry.

#### `type DiscoverData` (struct)

```go
type DiscoverData struct {
	// SpecURL is the URL to the instance OpenAPI specification.
	SpecURL string `json:"specUrl,omitempty"`
	// Scopes lists the API key scopes granted to the caller.
	Scopes []string `json:"scopes,omitempty"`
	// Resources holds discovered API resource metadata.
	Resources json.RawMessage `json:"resources,omitempty"`
	// Filters holds the applied discovery filters.
	Filters json.RawMessage `json:"filters,omitempty"`
}
```

DiscoverData holds capability discovery details inside [DiscoverResponse].

**Campos:**

- `SpecURL` (`string`) — tag ``json:"specUrl,omitempty"``: SpecURL is the URL to the instance OpenAPI specification.
- `Scopes` (`[]string`) — tag ``json:"scopes,omitempty"``: Scopes lists the API key scopes granted to the caller.
- `Resources` (`json.RawMessage`) — tag ``json:"resources,omitempty"``: Resources holds discovered API resource metadata.
- `Filters` (`json.RawMessage`) — tag ``json:"filters,omitempty"``: Filters holds the applied discovery filters.

#### `type DiscoverOptions` (struct)

```go
type DiscoverOptions struct {
	// Include requests additional metadata (for example, "schemas").
	Include string
	// Resource filters discovery output to a specific resource name.
	Resource string
	// Operation filters discovery output to a specific operation.
	Operation string
}
```

DiscoverOptions configures [InsightsService.Discover].

**Campos:**

- `Include` (`string`): Include requests additional metadata (for example, "schemas").
- `Resource` (`string`): Resource filters discovery output to a specific resource name.
- `Operation` (`string`): Operation filters discovery output to a specific operation.

#### `type DiscoverResponse` (struct)

```go
type DiscoverResponse struct {
	// Data holds the discovered API capabilities.
	Data DiscoverData `json:"data"`
}
```

DiscoverResponse is returned by [InsightsService.Discover].

**Campos:**

- `Data` (`DiscoverData`) — tag ``json:"data"``: Data holds the discovered API capabilities.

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

#### `type Execution` (struct)

```go
type Execution struct {
	// ID is the unique execution identifier (accepts both string and number).
	ID FlexID `json:"id"`
	// Finished reports whether the execution has completed.
	Finished bool `json:"finished"`
	// Mode is the trigger mode that started the execution.
	Mode ExecutionMode `json:"mode"`
	// Status is the current execution status.
	Status ExecutionStatus `json:"status"`
	// WorkflowID is the identifier of the executed workflow.
	WorkflowID string `json:"workflowId,omitempty"`
	// WorkflowVersionID is the version identifier of the executed workflow.
	WorkflowVersionID string `json:"workflowVersionId,omitempty"`
	// RetryOf is the identifier of the original execution if this is a retry.
	RetryOf FlexID `json:"retryOf,omitempty"`
	// RetrySuccessId is the identifier of the successful retry execution, if any.
	RetrySuccessID FlexID `json:"retrySuccessId,omitempty"`
	// StoredAt indicates where execution data is stored ("db", "fs", "s3", "az").
	StoredAt string `json:"storedAt,omitempty"`
	// Data holds execution run data and redaction metadata when includeData is true.
	Data *ExecutionData `json:"data,omitempty"`
	// DataTooLargeToDisplay reports whether execution data exceeded display limits.
	DataTooLargeToDisplay bool `json:"dataTooLargeToDisplay,omitempty"`
	// CustomData holds custom execution metadata key-value pairs.
	CustomData json.RawMessage `json:"customData,omitempty"`
	// WorkflowData holds the workflow snapshot associated with the execution.
	WorkflowData json.RawMessage `json:"workflowData,omitempty"`
	// Annotation holds execution annotation metadata (vote and tags).
	Annotation *ExecutionAnnotation `json:"annotation,omitempty"`
	// TracingContext holds distributed tracing context headers, when present.
	TracingContext *ExecutionTracingContext `json:"tracingContext,omitempty"`
	// DeduplicationKey is the execution deduplication key, if set.
	DeduplicationKey string `json:"deduplicationKey,omitempty"`
	// BinaryDataSizeBytes is the size in bytes of binary data stored for this execution.
	BinaryDataSizeBytes int64 `json:"binaryDataSizeBytes,omitempty"`
	// JSONSizeBytes is the size in bytes of JSON data stored for this execution.
	JSONSizeBytes int64 `json:"jsonSizeBytes,omitempty"`
	// UsedPrivateCredentials reports whether private credentials were used.
	UsedPrivateCredentials bool `json:"usedPrivateCredentials,omitempty"`
	// CreatedAt is the timestamp when the execution record was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// StartedAt is the timestamp when the execution began.
	StartedAt *time.Time `json:"startedAt,omitempty"`
	// StoppedAt is the timestamp when the execution stopped.
	StoppedAt *time.Time `json:"stoppedAt,omitempty"`
	// WaitTill is the timestamp until which a waiting execution is paused.
	WaitTill *time.Time `json:"waitTill,omitempty"`
	// DeletedAt is the soft-deletion timestamp, if any.
	DeletedAt *time.Time `json:"deletedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Execution represents an n8n workflow execution record.

**Campos:**

- `ID` (`FlexID`) — tag ``json:"id"``: ID is the unique execution identifier (accepts both string and number).
- `Finished` (`bool`) — tag ``json:"finished"``: Finished reports whether the execution has completed.
- `Mode` (`ExecutionMode`) — tag ``json:"mode"``: Mode is the trigger mode that started the execution.
- `Status` (`ExecutionStatus`) — tag ``json:"status"``: Status is the current execution status.
- `WorkflowID` (`string`) — tag ``json:"workflowId,omitempty"``: WorkflowID is the identifier of the executed workflow.
- `WorkflowVersionID` (`string`) — tag ``json:"workflowVersionId,omitempty"``: WorkflowVersionID is the version identifier of the executed workflow.
- `RetryOf` (`FlexID`) — tag ``json:"retryOf,omitempty"``: RetryOf is the identifier of the original execution if this is a retry.
- `RetrySuccessID` (`FlexID`) — tag ``json:"retrySuccessId,omitempty"``: RetrySuccessId is the identifier of the successful retry execution, if any.
- `StoredAt` (`string`) — tag ``json:"storedAt,omitempty"``: StoredAt indicates where execution data is stored ("db", "fs", "s3", "az").
- `Data` (`*ExecutionData`) — tag ``json:"data,omitempty"``: Data holds execution run data and redaction metadata when includeData is true.
- `DataTooLargeToDisplay` (`bool`) — tag ``json:"dataTooLargeToDisplay,omitempty"``: DataTooLargeToDisplay reports whether execution data exceeded display limits.
- `CustomData` (`json.RawMessage`) — tag ``json:"customData,omitempty"``: CustomData holds custom execution metadata key-value pairs.
- `WorkflowData` (`json.RawMessage`) — tag ``json:"workflowData,omitempty"``: WorkflowData holds the workflow snapshot associated with the execution.
- `Annotation` (`*ExecutionAnnotation`) — tag ``json:"annotation,omitempty"``: Annotation holds execution annotation metadata (vote and tags).
- `TracingContext` (`*ExecutionTracingContext`) — tag ``json:"tracingContext,omitempty"``: TracingContext holds distributed tracing context headers, when present.
- `DeduplicationKey` (`string`) — tag ``json:"deduplicationKey,omitempty"``: DeduplicationKey is the execution deduplication key, if set.
- `BinaryDataSizeBytes` (`int64`) — tag ``json:"binaryDataSizeBytes,omitempty"``: BinaryDataSizeBytes is the size in bytes of binary data stored for this execution.
- `JSONSizeBytes` (`int64`) — tag ``json:"jsonSizeBytes,omitempty"``: JSONSizeBytes is the size in bytes of JSON data stored for this execution.
- `UsedPrivateCredentials` (`bool`) — tag ``json:"usedPrivateCredentials,omitempty"``: UsedPrivateCredentials reports whether private credentials were used.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the execution record was created.
- `StartedAt` (`*time.Time`) — tag ``json:"startedAt,omitempty"``: StartedAt is the timestamp when the execution began.
- `StoppedAt` (`*time.Time`) — tag ``json:"stoppedAt,omitempty"``: StoppedAt is the timestamp when the execution stopped.
- `WaitTill` (`*time.Time`) — tag ``json:"waitTill,omitempty"``: WaitTill is the timestamp until which a waiting execution is paused.
- `DeletedAt` (`*time.Time`) — tag ``json:"deletedAt,omitempty"``: DeletedAt is the soft-deletion timestamp, if any.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields across round-trips.

**Métodos:**

```go
func (e Execution) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes an [Execution] including any unknown fields in Extra.

```go
func (e *Execution) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [Execution] while preserving unknown fields in Extra.

#### `type ExecutionAnnotation` (struct)

```go
type ExecutionAnnotation struct {
	// ID is the unique annotation identifier.
	ID int64 `json:"id"`
	// Vote is the user vote ("up" or "down"), if any.
	Vote string `json:"vote,omitempty"`
	// Tags holds annotation tags.
	Tags []Tag `json:"tags,omitempty"`
}
```

ExecutionAnnotation holds user evaluation annotations on an execution.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID is the unique annotation identifier.
- `Vote` (`string`) — tag ``json:"vote,omitempty"``: Vote is the user vote ("up" or "down"), if any.
- `Tags` (`[]Tag`) — tag ``json:"tags,omitempty"``: Tags holds annotation tags.

#### `type ExecutionData` (struct)

```go
type ExecutionData struct {
	// RedactionInfo describes whether execution data was redacted.
	RedactionInfo *ExecutionRedactionInfo `json:"redactionInfo,omitempty"`
}
```

ExecutionData holds execution run payload details and redaction metadata.

**Campos:**

- `RedactionInfo` (`*ExecutionRedactionInfo`) — tag ``json:"redactionInfo,omitempty"``: RedactionInfo describes whether execution data was redacted.

#### `type ExecutionGetOptions` (struct)

```go
type ExecutionGetOptions struct {
	// IncludeData includes full node execution data when true.
	IncludeData *bool
	// IgnoreDataSizeLimit bypasses the execution payload size cap when true.
	IgnoreDataSizeLimit *bool
	// RedactExecutionData controls whether execution data is redacted.
	RedactExecutionData *bool
}
```

ExecutionGetOptions configures [ExecutionsService.Get].

**Campos:**

- `IncludeData` (`*bool`): IncludeData includes full node execution data when true.
- `IgnoreDataSizeLimit` (`*bool`): IgnoreDataSizeLimit bypasses the execution payload size cap when true.
- `RedactExecutionData` (`*bool`): RedactExecutionData controls whether execution data is redacted.

#### `type ExecutionLimitPolicy` (struct)

```go
type ExecutionLimitPolicy struct {
	// ID is the unique policy UUID.
	ID string `json:"id,omitempty"`
	// Name is the policy display name.
	Name string `json:"name"`
	// MaxExecutions is the execution limit per period (null for unlimited).
	MaxExecutions Nullable[int] `json:"maxExecutions,omitzero"`
	// PeriodUnit is the quota period ("day", "week", or "month").
	PeriodUnit string `json:"periodUnit"`
	// ProjectCount is the number of projects currently assigned to this policy.
	ProjectCount int `json:"projectCount,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ExecutionLimitPolicy represents a reusable execution limit policy (v3+,
Enterprise).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique policy UUID.
- `Name` (`string`) — tag ``json:"name"``: Name is the policy display name.
- `MaxExecutions` (`Nullable[int]`) — tag ``json:"maxExecutions,omitzero"``: MaxExecutions is the execution limit per period (null for unlimited).
- `PeriodUnit` (`string`) — tag ``json:"periodUnit"``: PeriodUnit is the quota period ("day", "week", or "month").
- `ProjectCount` (`int`) — tag ``json:"projectCount,omitempty"``: ProjectCount is the number of projects currently assigned to this policy.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p ExecutionLimitPolicy) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes an [ExecutionLimitPolicy] including any unknown fields preserved in Extra.

```go
func (p *ExecutionLimitPolicy) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes an [ExecutionLimitPolicy] and preserves unknown fields in Extra.

#### `type ExecutionLimitPolicyDuplicateRequest` (struct)

```go
type ExecutionLimitPolicyDuplicateRequest struct {
	// Name is the display name for the duplicated policy.
	Name string `json:"name"`
}
```

ExecutionLimitPolicyDuplicateRequest holds parameters for
[ExecutionLimitsService.DuplicatePolicy].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the display name for the duplicated policy.

#### `type ExecutionLimitPolicyProject` (struct)

```go
type ExecutionLimitPolicyProject struct {
	// ID is the project identifier.
	ID string `json:"id"`
	// Name is the project display name.
	Name string `json:"name"`
}
```

ExecutionLimitPolicyProject identifies a project assigned to an execution
limit policy.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the project identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the project display name.

#### `type ExecutionLimitPolicyProjectsRequest` (struct)

```go
type ExecutionLimitPolicyProjectsRequest struct {
	// ProjectIDs lists the project IDs to assign to the policy.
	ProjectIDs []string `json:"projectIds"`
}
```

ExecutionLimitPolicyProjectsRequest holds parameters for
[ExecutionLimitsService.AssignPolicyProjects].

**Campos:**

- `ProjectIDs` (`[]string`) — tag ``json:"projectIds"``: ProjectIDs lists the project IDs to assign to the policy.

#### `type ExecutionLimitScopePolicy` (struct)

```go
type ExecutionLimitScopePolicy struct {
	// PolicyID is the assigned policy UUID (null to clear the default).
	PolicyID Nullable[string] `json:"policyId,omitzero"`
	// PolicyName is the assigned policy display name when returned.
	PolicyName string `json:"policyName,omitempty"`
}
```

ExecutionLimitScopePolicy binds a default execution limit policy to a scope
("newProjects" or "personalProjects") (v3+, Enterprise).

**Campos:**

- `PolicyID` (`Nullable[string]`) — tag ``json:"policyId,omitzero"``: PolicyID is the assigned policy UUID (null to clear the default).
- `PolicyName` (`string`) — tag ``json:"policyName,omitempty"``: PolicyName is the assigned policy display name when returned.

#### `type ExecutionLimitUsage` (struct)

```go
type ExecutionLimitUsage struct {
	// ProjectID is set on project usage entries and empty on instance usage.
	ProjectID string `json:"projectId,omitempty"`
	// Source is "none", "project", or "policy" on project usage entries.
	Source string `json:"source,omitempty"`
	// PolicyID is the assigned policy UUID when Source is "policy".
	PolicyID string `json:"policyId,omitempty"`
	// PolicyName is the assigned policy display name when Source is "policy".
	PolicyName string `json:"policyName,omitempty"`
	// MaxExecutions is the configured quota limit, if any.
	MaxExecutions *int `json:"maxExecutions,omitempty"`
	// WorkflowExecutions is the number of executions consumed in the period.
	WorkflowExecutions *int `json:"workflowExecutions,omitempty"`
	// Remaining is the remaining executions in the period, if limited.
	Remaining *int `json:"remaining,omitempty"`
	// PeriodUnit is the quota period ("day", "week", "month", or "").
	PeriodUnit string `json:"periodUnit,omitempty"`
	// PeriodStart is the period start date string (YYYY-MM-DD).
	PeriodStart string `json:"periodStart,omitempty"`
	// ResetsAt is the timestamp when the quota resets.
	ResetsAt *time.Time `json:"resetsAt,omitempty"`
}
```

ExecutionLimitUsage reports execution quota usage for the instance or a
project (v3+, Enterprise).

**Campos:**

- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID is set on project usage entries and empty on instance usage.
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source is "none", "project", or "policy" on project usage entries.
- `PolicyID` (`string`) — tag ``json:"policyId,omitempty"``: PolicyID is the assigned policy UUID when Source is "policy".
- `PolicyName` (`string`) — tag ``json:"policyName,omitempty"``: PolicyName is the assigned policy display name when Source is "policy".
- `MaxExecutions` (`*int`) — tag ``json:"maxExecutions,omitempty"``: MaxExecutions is the configured quota limit, if any.
- `WorkflowExecutions` (`*int`) — tag ``json:"workflowExecutions,omitempty"``: WorkflowExecutions is the number of executions consumed in the period.
- `Remaining` (`*int`) — tag ``json:"remaining,omitempty"``: Remaining is the remaining executions in the period, if limited.
- `PeriodUnit` (`string`) — tag ``json:"periodUnit,omitempty"``: PeriodUnit is the quota period ("day", "week", "month", or "").
- `PeriodStart` (`string`) — tag ``json:"periodStart,omitempty"``: PeriodStart is the period start date string (YYYY-MM-DD).
- `ResetsAt` (`*time.Time`) — tag ``json:"resetsAt,omitempty"``: ResetsAt is the timestamp when the quota resets.

#### `type ExecutionLimitsService` (struct)

```go
type ExecutionLimitsService struct {
	// client is the owning SDK client.
	client *Client
}
```

ExecutionLimitsService provides operations on execution limits, policies,
scopes, and usage quotas. Available in n8n v3+ and requires a paid n8n
Enterprise license.

**Métodos:**

```go
func (s *ExecutionLimitsService) AssignPolicyProjects(ctx context.Context, policyID string, in ExecutionLimitPolicyProjectsRequest, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `in ExecutionLimitPolicyProjectsRequest`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

AssignPolicyProjects assigns projects to an execution limit policy (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) CreatePolicy(ctx context.Context, in ExecutionLimitPolicy, opts ...CallOption) (*ExecutionLimitPolicy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExecutionLimitPolicy`, `opts ...CallOption`
- **Retornos:** `*ExecutionLimitPolicy`, `*Response`, `error`

CreatePolicy creates a new execution limit policy (v3+, Enterprise).
Read-only fields and Extra on in are omitted.

```go
func (s *ExecutionLimitsService) DeletePolicy(ctx context.Context, policyID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

DeletePolicy permanently deletes an execution limit policy (v3+, Enterprise).
This operation deletes data and is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *ExecutionLimitsService) DeleteProjectLimit(ctx context.Context, projectID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

DeleteProjectLimit removes a project's execution limit override (v3+, Enterprise).
This operation deletes configuration and is never retried automatically
unless [WithIdempotencyKey] is supplied.

```go
func (s *ExecutionLimitsService) DuplicatePolicy(ctx context.Context, policyID string, in ExecutionLimitPolicyDuplicateRequest, opts ...CallOption) (*ExecutionLimitPolicy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `in ExecutionLimitPolicyDuplicateRequest`, `opts ...CallOption`
- **Retornos:** `*ExecutionLimitPolicy`, `*Response`, `error`

DuplicatePolicy creates a copy of an existing execution limit policy (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) GetInstanceLimit(ctx context.Context) (*InstanceExecutionLimit, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*InstanceExecutionLimit`, `*Response`, `error`

GetInstanceLimit retrieves the global instance execution limit (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) GetInstanceUsage(ctx context.Context) (*ExecutionLimitUsage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*ExecutionLimitUsage`, `*Response`, `error`

GetInstanceUsage retrieves current instance execution quota usage (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) GetPolicy(ctx context.Context, policyID string) (*ExecutionLimitPolicy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`
- **Retornos:** `*ExecutionLimitPolicy`, `*Response`, `error`

GetPolicy retrieves an execution limit policy by UUID (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) GetProjectLimit(ctx context.Context, projectID string) (*ProjectExecutionLimit, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`
- **Retornos:** `*ProjectExecutionLimit`, `*Response`, `error`

GetProjectLimit retrieves the execution limit configuration for a project (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) GetProjectUsage(ctx context.Context, projectID string) (*ExecutionLimitUsage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`
- **Retornos:** `*ExecutionLimitUsage`, `*Response`, `error`

GetProjectUsage retrieves execution quota usage for a specific project (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) GetScopePolicy(ctx context.Context, scope string) (*ExecutionLimitScopePolicy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `scope string`
- **Retornos:** `*ExecutionLimitScopePolicy`, `*Response`, `error`

GetScopePolicy retrieves the default execution limit policy for scope
("newProjects" or "personalProjects") (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) ListPolicies(ctx context.Context, opts ListOptions) (Page[ExecutionLimitPolicy], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[ExecutionLimitPolicy]`, `*Response`, `error`

ListPolicies returns a single page of execution limit policies (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) ListPolicyProjects(ctx context.Context, policyID string, opts ListOptions) (Page[ExecutionLimitPolicyProject], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `opts ListOptions`
- **Retornos:** `Page[ExecutionLimitPolicyProject]`, `*Response`, `error`

ListPolicyProjects returns a page of projects assigned to a policy (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) ListProjectUsage(ctx context.Context, opts ListOptions) (Page[ExecutionLimitUsage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[ExecutionLimitUsage]`, `*Response`, `error`

ListProjectUsage returns a page of execution quota usage across projects (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) PutInstanceLimit(ctx context.Context, in InstanceExecutionLimit, opts ...CallOption) (*InstanceExecutionLimit, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in InstanceExecutionLimit`, `opts ...CallOption`
- **Retornos:** `*InstanceExecutionLimit`, `*Response`, `error`

PutInstanceLimit updates the global instance execution limit (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) PutProjectLimit(ctx context.Context, projectID string, in ProjectExecutionLimit, opts ...CallOption) (*ProjectExecutionLimit, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `in ProjectExecutionLimit`, `opts ...CallOption`
- **Retornos:** `*ProjectExecutionLimit`, `*Response`, `error`

PutProjectLimit sets a project-specific execution limit or binds a policy (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) PutScopePolicy(ctx context.Context, scope string, in ExecutionLimitScopePolicy, opts ...CallOption) (*ExecutionLimitScopePolicy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `scope string`, `in ExecutionLimitScopePolicy`, `opts ...CallOption`
- **Retornos:** `*ExecutionLimitScopePolicy`, `*Response`, `error`

PutScopePolicy sets or clears the default execution limit policy for scope
("newProjects" or "personalProjects") (v3+, Enterprise).

```go
func (s *ExecutionLimitsService) UnassignPolicyProjects(ctx context.Context, policyID string, projectIDs []string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `projectIDs []string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

UnassignPolicyProjects removes projects from an execution limit policy (v3+, Enterprise).
This operation modifies policy assignments and is never retried automatically
unless [WithIdempotencyKey] is supplied.

```go
func (s *ExecutionLimitsService) UpdatePolicy(ctx context.Context, policyID string, in ExecutionLimitPolicy, opts ...CallOption) (*ExecutionLimitPolicy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `in ExecutionLimitPolicy`, `opts ...CallOption`
- **Retornos:** `*ExecutionLimitPolicy`, `*Response`, `error`

UpdatePolicy updates an execution limit policy by UUID (v3+, Enterprise).
Read-only fields and Extra on in are omitted.

#### `type ExecutionListOptions` (struct)

```go
type ExecutionListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// IncludeData includes full node execution data when true. Defaults to false
	// on the server because payloads can be large.
	IncludeData *bool
	// IgnoreDataSizeLimit bypasses the execution payload size cap when true.
	IgnoreDataSizeLimit *bool
	// RedactExecutionData controls whether execution data is redacted.
	RedactExecutionData *bool
	// Status filters executions by status.
	Status ExecutionStatus
	// WorkflowID filters executions belonging to a specific workflow.
	WorkflowID string
	// ProjectID filters executions belonging to a specific project.
	ProjectID string
	// StartedAfter filters executions started after this timestamp (RFC 3339).
	StartedAfter *time.Time
	// StartedBefore filters executions started before this timestamp (RFC 3339).
	StartedBefore *time.Time
}
```

ExecutionListOptions configures filtering and pagination for
[ExecutionsService.List] and [ExecutionsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `IncludeData` (`*bool`): IncludeData includes full node execution data when true. Defaults to false
- `IgnoreDataSizeLimit` (`*bool`): IgnoreDataSizeLimit bypasses the execution payload size cap when true.
- `RedactExecutionData` (`*bool`): RedactExecutionData controls whether execution data is redacted.
- `Status` (`ExecutionStatus`): Status filters executions by status.
- `WorkflowID` (`string`): WorkflowID filters executions belonging to a specific workflow.
- `ProjectID` (`string`): ProjectID filters executions belonging to a specific project.
- `StartedAfter` (`*time.Time`): StartedAfter filters executions started after this timestamp (RFC 3339).
- `StartedBefore` (`*time.Time`): StartedBefore filters executions started before this timestamp (RFC 3339).

#### `type ExecutionMode` (named)

```go
type ExecutionMode string
```

ExecutionMode represents how a workflow execution was triggered.

#### `type ExecutionRedactionInfo` (struct)

```go
type ExecutionRedactionInfo struct {
	// CanReveal reports whether the caller may request unredacted data.
	CanReveal bool `json:"canReveal,omitempty"`
	// IsRedacted reports whether the returned execution data is redacted.
	IsRedacted bool `json:"isRedacted,omitempty"`
	// Reason explains why execution data was redacted.
	Reason string `json:"reason,omitempty"`
}
```

ExecutionRedactionInfo describes execution data redaction status.

**Campos:**

- `CanReveal` (`bool`) — tag ``json:"canReveal,omitempty"``: CanReveal reports whether the caller may request unredacted data.
- `IsRedacted` (`bool`) — tag ``json:"isRedacted,omitempty"``: IsRedacted reports whether the returned execution data is redacted.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason explains why execution data was redacted.

#### `type ExecutionRetryRequest` (struct)

```go
type ExecutionRetryRequest struct {
	// LoadWorkflow reloads the latest workflow definition instead of the version
	// saved with the failed execution when true.
	LoadWorkflow *bool `json:"loadWorkflow,omitempty"`
}
```

ExecutionRetryRequest configures [ExecutionsService.Retry].

**Campos:**

- `LoadWorkflow` (`*bool`) — tag ``json:"loadWorkflow,omitempty"``: LoadWorkflow reloads the latest workflow definition instead of the version

#### `type ExecutionStatus` (named)

```go
type ExecutionStatus string
```

ExecutionStatus represents the lifecycle state of a workflow execution.

#### `type ExecutionStopManyRequest` (struct)

```go
type ExecutionStopManyRequest struct {
	// Status lists the execution statuses to stop ("queued", "running", "waiting").
	Status []ExecutionStatus `json:"status"`
	// WorkflowID optionally limits stopping to a single workflow.
	WorkflowID string `json:"workflowId,omitempty"`
	// StartedAfter optionally limits stopping to executions started after this time.
	StartedAfter *time.Time `json:"startedAfter,omitempty"`
	// StartedBefore optionally limits stopping to executions started before this time.
	StartedBefore *time.Time `json:"startedBefore,omitempty"`
}
```

ExecutionStopManyRequest configures [ExecutionsService.StopMany].

**Campos:**

- `Status` (`[]ExecutionStatus`) — tag ``json:"status"``: Status lists the execution statuses to stop ("queued", "running", "waiting").
- `WorkflowID` (`string`) — tag ``json:"workflowId,omitempty"``: WorkflowID optionally limits stopping to a single workflow.
- `StartedAfter` (`*time.Time`) — tag ``json:"startedAfter,omitempty"``: StartedAfter optionally limits stopping to executions started after this time.
- `StartedBefore` (`*time.Time`) — tag ``json:"startedBefore,omitempty"``: StartedBefore optionally limits stopping to executions started before this time.

#### `type ExecutionStopManyResult` (struct)

```go
type ExecutionStopManyResult struct {
	// Stopped is the number of executions stopped.
	Stopped int `json:"stopped"`
}
```

ExecutionStopManyResult is returned by [ExecutionsService.StopMany].

**Campos:**

- `Stopped` (`int`) — tag ``json:"stopped"``: Stopped is the number of executions stopped.

#### `type ExecutionTracingContext` (struct)

```go
type ExecutionTracingContext struct {
	// Traceparent is the W3C traceparent header value.
	Traceparent string `json:"traceparent"`
	// Tracestate is the optional W3C tracestate header value.
	Tracestate string `json:"tracestate,omitempty"`
}
```

ExecutionTracingContext holds W3C trace context attached to an execution.

**Campos:**

- `Traceparent` (`string`) — tag ``json:"traceparent"``: Traceparent is the W3C traceparent header value.
- `Tracestate` (`string`) — tag ``json:"tracestate,omitempty"``: Tracestate is the optional W3C tracestate header value.

#### `type ExecutionsService` (struct)

```go
type ExecutionsService struct {
	// client is the owning SDK client.
	client *Client
}
```

ExecutionsService provides operations on n8n workflow executions and
execution tags.

**Métodos:**

```go
func (s *ExecutionsService) All(ctx context.Context, opts ExecutionListOptions) iter.Seq2[Execution, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ExecutionListOptions`
- **Retornos:** `iter.Seq2[Execution, error]`

All returns an iterator over all workflow executions matching opts.

```go
func (s *ExecutionsService) Delete(ctx context.Context, executionID string, opts ...CallOption) (*Execution, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `executionID string`, `opts ...CallOption`
- **Retornos:** `*Execution`, `*Response`, `error`

Delete permanently deletes an execution from history. This operation deletes
data and is never retried automatically unless [WithIdempotencyKey] is
supplied.

```go
func (s *ExecutionsService) Get(ctx context.Context, executionID string, opts ExecutionGetOptions) (*Execution, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `executionID string`, `opts ExecutionGetOptions`
- **Retornos:** `*Execution`, `*Response`, `error`

Get retrieves a single execution by ID.

```go
func (s *ExecutionsService) GetTags(ctx context.Context, executionID string) ([]Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `executionID string`
- **Retornos:** `[]Tag`, `*Response`, `error`

GetTags returns all tags attached to an execution.

```go
func (s *ExecutionsService) List(ctx context.Context, opts ExecutionListOptions) (Page[Execution], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ExecutionListOptions`
- **Retornos:** `Page[Execution]`, `*Response`, `error`

List returns a single page of workflow executions matching opts.

```go
func (s *ExecutionsService) Retry(ctx context.Context, executionID string, in *ExecutionRetryRequest, opts ...CallOption) (*Execution, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `executionID string`, `in *ExecutionRetryRequest`, `opts ...CallOption`
- **Retornos:** `*Execution`, `*Response`, `error`

Retry re-executes a failed execution. Because this triggers a workflow
execution, it is never retried automatically unless [WithIdempotencyKey] is
supplied.

```go
func (s *ExecutionsService) Stop(ctx context.Context, executionID string, opts ...CallOption) (*Execution, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `executionID string`, `opts ...CallOption`
- **Retornos:** `*Execution`, `*Response`, `error`

Stop stops a running or waiting execution. This operation interrupts a live
execution and is never retried automatically unless [WithIdempotencyKey] is
supplied.

```go
func (s *ExecutionsService) StopMany(ctx context.Context, in ExecutionStopManyRequest, opts ...CallOption) (*ExecutionStopManyResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in ExecutionStopManyRequest`, `opts ...CallOption`
- **Retornos:** `*ExecutionStopManyResult`, `*Response`, `error`

StopMany stops multiple running, queued, or waiting executions matching in.
This operation interrupts live executions and is never retried automatically
unless [WithIdempotencyKey] is supplied.

```go
func (s *ExecutionsService) UpdateTags(ctx context.Context, executionID string, tags []TagRef, opts ...CallOption) ([]Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `executionID string`, `tags []TagRef`, `opts ...CallOption`
- **Retornos:** `[]Tag`, `*Response`, `error`

UpdateTags replaces the tags attached to an execution.

#### `type FlexID` (named)

```go
type FlexID string
```

FlexID is a resource identifier that unmarshals from either a JSON string or
a JSON number (such as n8n execution IDs, which arrive as strings on GET and
as numbers on DELETE) as well as JSON null.

**Métodos:**

```go
func (id *FlexID) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON string, number, or null into id.

#### `type Folder` (struct)

```go
type Folder struct {
	// ID is the unique folder identifier.
	ID string `json:"id"`
	// Name is the folder display name.
	Name string `json:"name"`
	// ParentFolderID is the parent folder identifier, if nested.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// ParentFolder holds parent folder metadata when returned in list responses.
	ParentFolder *FolderParentRef `json:"parentFolder,omitempty"`
	// HomeProject holds owning project metadata when returned in list responses.
	HomeProject *FolderHomeProject `json:"homeProject,omitempty"`
	// Path lists the folder path segments from project root.
	Path []string `json:"path,omitempty"`
	// Tags holds tags associated with workflows in the folder.
	Tags []Tag `json:"tags,omitempty"`
	// SubFolderCount is the number of direct subfolders (list response).
	SubFolderCount int `json:"subFolderCount,omitempty"`
	// WorkflowCount is the number of workflows in the folder (list response).
	WorkflowCount int `json:"workflowCount,omitempty"`
	// TotalSubFolders is the total subfolder count (get response).
	TotalSubFolders int `json:"totalSubFolders,omitempty"`
	// TotalWorkflows is the total workflow count (get response).
	TotalWorkflows int `json:"totalWorkflows,omitempty"`
	// CreatedAt is the timestamp when the folder was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the folder was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Folder represents a folder inside an n8n project.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique folder identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the folder display name.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the parent folder identifier, if nested.
- `ParentFolder` (`*FolderParentRef`) — tag ``json:"parentFolder,omitempty"``: ParentFolder holds parent folder metadata when returned in list responses.
- `HomeProject` (`*FolderHomeProject`) — tag ``json:"homeProject,omitempty"``: HomeProject holds owning project metadata when returned in list responses.
- `Path` (`[]string`) — tag ``json:"path,omitempty"``: Path lists the folder path segments from project root.
- `Tags` (`[]Tag`) — tag ``json:"tags,omitempty"``: Tags holds tags associated with workflows in the folder.
- `SubFolderCount` (`int`) — tag ``json:"subFolderCount,omitempty"``: SubFolderCount is the number of direct subfolders (list response).
- `WorkflowCount` (`int`) — tag ``json:"workflowCount,omitempty"``: WorkflowCount is the number of workflows in the folder (list response).
- `TotalSubFolders` (`int`) — tag ``json:"totalSubFolders,omitempty"``: TotalSubFolders is the total subfolder count (get response).
- `TotalWorkflows` (`int`) — tag ``json:"totalWorkflows,omitempty"``: TotalWorkflows is the total workflow count (get response).
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the folder was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the folder was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields across round-trips.

**Métodos:**

```go
func (f Folder) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Folder] including any unknown fields in Extra.

```go
func (f *Folder) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Folder] while preserving unknown fields in Extra.

#### `type FolderHomeProject` (struct)

```go
type FolderHomeProject struct {
	// ID is the project identifier.
	ID string `json:"id"`
	// Name is the project display name.
	Name string `json:"name"`
	// Type is the project kind ("personal" or "team").
	Type string `json:"type"`
	// Icon holds optional project icon metadata.
	Icon *ProjectIconDetail `json:"icon,omitempty"`
}
```

FolderHomeProject summarizes the project containing a [Folder].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the project identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the project display name.
- `Type` (`string`) — tag ``json:"type"``: Type is the project kind ("personal" or "team").
- `Icon` (`*ProjectIconDetail`) — tag ``json:"icon,omitempty"``: Icon holds optional project icon metadata.

#### `type FolderList` (struct)

```go
type FolderList struct {
	// Data holds the matching folders.
	Data []Folder `json:"data"`
	// Count is the total count of matching folders.
	Count int `json:"count"`
}
```

FolderList is returned by [ProjectsService.ListFolders].

**Campos:**

- `Data` (`[]Folder`) — tag ``json:"data"``: Data holds the matching folders.
- `Count` (`int`) — tag ``json:"count"``: Count is the total count of matching folders.

#### `type FolderListOptions` (struct)

```go
type FolderListOptions struct {
	// Filter is an optional JSON-encoded filter expression.
	Filter string
	// Select is an optional field selection expression.
	Select string
	// SortBy specifies the sort order (for example, "name:asc").
	SortBy string
	// Skip is the pagination offset (number of items to skip).
	Skip int
	// Take is the maximum number of items to return.
	Take int
}
```

FolderListOptions configures [ProjectsService.ListFolders].

**Campos:**

- `Filter` (`string`): Filter is an optional JSON-encoded filter expression.
- `Select` (`string`): Select is an optional field selection expression.
- `SortBy` (`string`): SortBy specifies the sort order (for example, "name:asc").
- `Skip` (`int`): Skip is the pagination offset (number of items to skip).
- `Take` (`int`): Take is the maximum number of items to return.

#### `type FolderParentRef` (struct)

```go
type FolderParentRef struct {
	// ID is the parent folder identifier.
	ID string `json:"id"`
	// Name is the parent folder name.
	Name string `json:"name,omitempty"`
	// ParentFolderID is the grandparent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
}
```

FolderParentRef references the parent folder of a [Folder].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the parent folder identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the parent folder name.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the grandparent folder identifier, if any.

#### `type FolderUpsert` (struct)

```go
type FolderUpsert struct {
	// Name is the folder display name.
	Name string `json:"name,omitempty"`
	// ParentFolderID is the optional parent folder identifier.
	ParentFolderID string `json:"parentFolderId,omitempty"`
}
```

FolderUpsert holds parameters for [ProjectsService.CreateFolder] and
[ProjectsService.UpdateFolder].

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the folder display name.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the optional parent folder identifier.

#### `type InsightsMetric` (struct)

```go
type InsightsMetric struct {
	// Value is the metric numeric value.
	Value float64 `json:"value"`
	// Deviation is the percentage or delta deviation from the previous period.
	Deviation *float64 `json:"deviation,omitempty"`
	// Unit is the measurement unit ("count", "ratio", "minute", "millisecond").
	Unit string `json:"unit"`
}
```

InsightsMetric represents a single metric value with optional deviation and
unit in [InsightsSummary].

**Campos:**

- `Value` (`float64`) — tag ``json:"value"``: Value is the metric numeric value.
- `Deviation` (`*float64`) — tag ``json:"deviation,omitempty"``: Deviation is the percentage or delta deviation from the previous period.
- `Unit` (`string`) — tag ``json:"unit"``: Unit is the measurement unit ("count", "ratio", "minute", "millisecond").

#### `type InsightsService` (struct)

```go
type InsightsService struct {
	// client is the owning SDK client.
	client *Client
}
```

InsightsService provides instance insights summary metrics and Public API
capability discovery.

**Métodos:**

```go
func (s *InsightsService) Discover(ctx context.Context, opts DiscoverOptions) (*DiscoverResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts DiscoverOptions`
- **Retornos:** `*DiscoverResponse`, `*Response`, `error`

Discover returns the Public API capabilities and scopes available to the
current API key.

```go
func (s *InsightsService) Summary(ctx context.Context, opts InsightsSummaryOptions) (*InsightsSummary, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts InsightsSummaryOptions`
- **Retornos:** `*InsightsSummary`, `*Response`, `error`

Summary retrieves aggregated execution insights for the instance or project.

#### `type InsightsSummary` (struct)

```go
type InsightsSummary struct {
	// Total is the total number of workflow executions.
	Total InsightsMetric `json:"total"`
	// Failed is the number of failed workflow executions.
	Failed InsightsMetric `json:"failed"`
	// FailureRate is the ratio of failed executions to total executions.
	FailureRate InsightsMetric `json:"failureRate"`
	// TimeSaved is the estimated time saved in minutes.
	TimeSaved InsightsMetric `json:"timeSaved"`
	// AverageRunTime is the average execution duration in milliseconds.
	AverageRunTime InsightsMetric `json:"averageRunTime"`
}
```

InsightsSummary is returned by [InsightsService.Summary].

**Campos:**

- `Total` (`InsightsMetric`) — tag ``json:"total"``: Total is the total number of workflow executions.
- `Failed` (`InsightsMetric`) — tag ``json:"failed"``: Failed is the number of failed workflow executions.
- `FailureRate` (`InsightsMetric`) — tag ``json:"failureRate"``: FailureRate is the ratio of failed executions to total executions.
- `TimeSaved` (`InsightsMetric`) — tag ``json:"timeSaved"``: TimeSaved is the estimated time saved in minutes.
- `AverageRunTime` (`InsightsMetric`) — tag ``json:"averageRunTime"``: AverageRunTime is the average execution duration in milliseconds.

#### `type InsightsSummaryOptions` (struct)

```go
type InsightsSummaryOptions struct {
	// StartDate is the inclusive start of the summary window (RFC 3339).
	StartDate *time.Time
	// EndDate is the inclusive end of the summary window (RFC 3339).
	EndDate *time.Time
	// ProjectID optionally limits metrics to a specific project.
	ProjectID string
}
```

InsightsSummaryOptions configures [InsightsService.Summary].

**Campos:**

- `StartDate` (`*time.Time`): StartDate is the inclusive start of the summary window (RFC 3339).
- `EndDate` (`*time.Time`): EndDate is the inclusive end of the summary window (RFC 3339).
- `ProjectID` (`string`): ProjectID optionally limits metrics to a specific project.

#### `type InstanceExecutionLimit` (struct)

```go
type InstanceExecutionLimit struct {
	// MaxExecutions is the maximum executions allowed per period (null for unlimited).
	MaxExecutions Nullable[int] `json:"maxExecutions,omitzero"`
	// PeriodUnit is the quota period ("day", "week", or "month").
	PeriodUnit string `json:"periodUnit"`
}
```

InstanceExecutionLimit configures the global execution limit for the n8n
instance (v3+, Enterprise).

**Campos:**

- `MaxExecutions` (`Nullable[int]`) — tag ``json:"maxExecutions,omitzero"``: MaxExecutions is the maximum executions allowed per period (null for unlimited).
- `PeriodUnit` (`string`) — tag ``json:"periodUnit"``: PeriodUnit is the quota period ("day", "week", or "month").

#### `type LDAPConfiguration` (struct)

```go
type LDAPConfiguration struct {
	// LoginEnabled enables LDAP login.
	LoginEnabled bool `json:"loginEnabled"`
	// LoginLabel is the custom label shown on the login button.
	LoginLabel string `json:"loginLabel,omitempty"`
	// ConnectionURL is the LDAP server URL.
	ConnectionURL string `json:"connectionUrl,omitempty"`
	// ConnectionPort is the LDAP server port.
	ConnectionPort int `json:"connectionPort,omitempty"`
	// ConnectionSecurity is "none", "tls", or "startTls".
	ConnectionSecurity string `json:"connectionSecurity,omitempty"`
	// AllowUnauthorizedCerts permits self-signed TLS certificates when true.
	AllowUnauthorizedCerts bool `json:"allowUnauthorizedCerts,omitempty"`
	// BaseDN is the LDAP search base distinguished name.
	BaseDN string `json:"baseDn,omitempty"`
	// BindingAdminDN is the bind DN for LDAP queries.
	BindingAdminDN string `json:"bindingAdminDn,omitempty"`
	// BindingAdminPassword is the bind password stored as [Secret].
	BindingAdminPassword Secret `json:"bindingAdminPassword,omitzero"`
	// EmailAttribute is the LDAP attribute holding the user email.
	EmailAttribute string `json:"emailAttribute,omitempty"`
	// FirstNameAttribute is the LDAP attribute holding the user first name.
	FirstNameAttribute string `json:"firstNameAttribute,omitempty"`
	// LastNameAttribute is the LDAP attribute holding the user last name.
	LastNameAttribute string `json:"lastNameAttribute,omitempty"`
	// LDAPIDAttribute is the LDAP attribute holding the unique LDAP ID.
	LDAPIDAttribute string `json:"ldapIdAttribute,omitempty"`
	// LoginIDAttribute is the LDAP attribute used for login.
	LoginIDAttribute string `json:"loginIdAttribute,omitempty"`
	// UserFilter is the LDAP search filter for users.
	UserFilter string `json:"userFilter,omitempty"`
	// EnforceEmailUniqueness enforces unique email addresses across LDAP users.
	EnforceEmailUniqueness bool `json:"enforceEmailUniqueness,omitempty"`
	// LinkExistingAccountsByEmail links existing n8n users by email address.
	LinkExistingAccountsByEmail bool `json:"linkExistingAccountsByEmail,omitempty"`
	// SearchPageSize sets the LDAP search page size.
	SearchPageSize int `json:"searchPageSize,omitempty"`
	// SearchTimeout sets the LDAP search timeout in seconds.
	SearchTimeout int `json:"searchTimeout,omitempty"`
	// SynchronizationEnabled enables periodic LDAP user synchronization.
	SynchronizationEnabled bool `json:"synchronizationEnabled,omitempty"`
	// SynchronizationInterval sets the synchronization interval in minutes.
	SynchronizationInterval int `json:"synchronizationInterval,omitempty"`
}
```

LDAPConfiguration holds LDAP authentication and synchronization settings
(Enterprise). BindingAdminPassword uses [Secret] so it is never logged or
leaked in errors.

**Campos:**

- `LoginEnabled` (`bool`) — tag ``json:"loginEnabled"``: LoginEnabled enables LDAP login.
- `LoginLabel` (`string`) — tag ``json:"loginLabel,omitempty"``: LoginLabel is the custom label shown on the login button.
- `ConnectionURL` (`string`) — tag ``json:"connectionUrl,omitempty"``: ConnectionURL is the LDAP server URL.
- `ConnectionPort` (`int`) — tag ``json:"connectionPort,omitempty"``: ConnectionPort is the LDAP server port.
- `ConnectionSecurity` (`string`) — tag ``json:"connectionSecurity,omitempty"``: ConnectionSecurity is "none", "tls", or "startTls".
- `AllowUnauthorizedCerts` (`bool`) — tag ``json:"allowUnauthorizedCerts,omitempty"``: AllowUnauthorizedCerts permits self-signed TLS certificates when true.
- `BaseDN` (`string`) — tag ``json:"baseDn,omitempty"``: BaseDN is the LDAP search base distinguished name.
- `BindingAdminDN` (`string`) — tag ``json:"bindingAdminDn,omitempty"``: BindingAdminDN is the bind DN for LDAP queries.
- `BindingAdminPassword` (`Secret`) — tag ``json:"bindingAdminPassword,omitzero"``: BindingAdminPassword is the bind password stored as [Secret].
- `EmailAttribute` (`string`) — tag ``json:"emailAttribute,omitempty"``: EmailAttribute is the LDAP attribute holding the user email.
- `FirstNameAttribute` (`string`) — tag ``json:"firstNameAttribute,omitempty"``: FirstNameAttribute is the LDAP attribute holding the user first name.
- `LastNameAttribute` (`string`) — tag ``json:"lastNameAttribute,omitempty"``: LastNameAttribute is the LDAP attribute holding the user last name.
- `LDAPIDAttribute` (`string`) — tag ``json:"ldapIdAttribute,omitempty"``: LDAPIDAttribute is the LDAP attribute holding the unique LDAP ID.
- `LoginIDAttribute` (`string`) — tag ``json:"loginIdAttribute,omitempty"``: LoginIDAttribute is the LDAP attribute used for login.
- `UserFilter` (`string`) — tag ``json:"userFilter,omitempty"``: UserFilter is the LDAP search filter for users.
- `EnforceEmailUniqueness` (`bool`) — tag ``json:"enforceEmailUniqueness,omitempty"``: EnforceEmailUniqueness enforces unique email addresses across LDAP users.
- `LinkExistingAccountsByEmail` (`bool`) — tag ``json:"linkExistingAccountsByEmail,omitempty"``: LinkExistingAccountsByEmail links existing n8n users by email address.
- `SearchPageSize` (`int`) — tag ``json:"searchPageSize,omitempty"``: SearchPageSize sets the LDAP search page size.
- `SearchTimeout` (`int`) — tag ``json:"searchTimeout,omitempty"``: SearchTimeout sets the LDAP search timeout in seconds.
- `SynchronizationEnabled` (`bool`) — tag ``json:"synchronizationEnabled,omitempty"``: SynchronizationEnabled enables periodic LDAP user synchronization.
- `SynchronizationInterval` (`int`) — tag ``json:"synchronizationInterval,omitempty"``: SynchronizationInterval sets the synchronization interval in minutes.

#### `type LDAPSyncRequest` (struct)

```go
type LDAPSyncRequest struct {
	// Type is "live" or "dry".
	Type string `json:"type"`
}
```

LDAPSyncRequest holds parameters for [SettingsService.RunLDAPSync].

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is "live" or "dry".

#### `type LDAPSyncRun` (struct)

```go
type LDAPSyncRun struct {
	// ID is the numeric sync run identifier.
	ID int `json:"id"`
	// RunMode is "dry" or "live".
	RunMode string `json:"runMode"`
	// Status is the sync run outcome status.
	Status string `json:"status"`
	// Scanned is the count of scanned directory entries.
	Scanned int `json:"scanned"`
	// Created is the count of created user accounts.
	Created int `json:"created"`
	// Updated is the count of updated user accounts.
	Updated int `json:"updated"`
	// Disabled is the count of disabled user accounts.
	Disabled int `json:"disabled"`
	// Error holds any error message from the sync run.
	Error string `json:"error,omitempty"`
	// StartedAt is the timestamp when the sync started.
	StartedAt *time.Time `json:"startedAt,omitempty"`
	// EndedAt is the timestamp when the sync finished.
	EndedAt *time.Time `json:"endedAt,omitempty"`
}
```

LDAPSyncRun represents a single LDAP synchronization execution (Enterprise).

**Campos:**

- `ID` (`int`) — tag ``json:"id"``: ID is the numeric sync run identifier.
- `RunMode` (`string`) — tag ``json:"runMode"``: RunMode is "dry" or "live".
- `Status` (`string`) — tag ``json:"status"``: Status is the sync run outcome status.
- `Scanned` (`int`) — tag ``json:"scanned"``: Scanned is the count of scanned directory entries.
- `Created` (`int`) — tag ``json:"created"``: Created is the count of created user accounts.
- `Updated` (`int`) — tag ``json:"updated"``: Updated is the count of updated user accounts.
- `Disabled` (`int`) — tag ``json:"disabled"``: Disabled is the count of disabled user accounts.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error holds any error message from the sync run.
- `StartedAt` (`*time.Time`) — tag ``json:"startedAt,omitempty"``: StartedAt is the timestamp when the sync started.
- `EndedAt` (`*time.Time`) — tag ``json:"endedAt,omitempty"``: EndedAt is the timestamp when the sync finished.

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	// Limit is the maximum number of items requested per page (1 to 250). Zero
	// uses the server default (typically 100).
	Limit int
	// Cursor is the opaque pagination cursor from a previous [Page.NextCursor].
	Cursor string
}
```

ListOptions configures cursor pagination for list endpoints.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of items requested per page (1 to 250). Zero
- `Cursor` (`string`): Cursor is the opaque pagination cursor from a previous [Page.NextCursor].

#### `type LogStreamingCircuitBreaker` (struct)

```go
type LogStreamingCircuitBreaker struct {
	// MaxFailures is the failure threshold before opening the circuit.
	MaxFailures int `json:"maxFailures,omitempty"`
	// FailureWindow is the failure window duration in milliseconds.
	FailureWindow int `json:"failureWindow,omitempty"`
}
```

LogStreamingCircuitBreaker configures failure thresholds for a log streaming
destination.

**Campos:**

- `MaxFailures` (`int`) — tag ``json:"maxFailures,omitempty"``: MaxFailures is the failure threshold before opening the circuit.
- `FailureWindow` (`int`) — tag ``json:"failureWindow,omitempty"``: FailureWindow is the failure window duration in milliseconds.

#### `type LogStreamingDestination` (struct)

```go
type LogStreamingDestination struct {
	// ID is the unique destination identifier.
	ID string `json:"id,omitempty"`
	// Type is "webhook", "syslog", or "sentry".
	Type string `json:"type"`
	// Label is the human-readable destination label.
	Label string `json:"label"`
	// Enabled enables or disables event delivery to this destination.
	Enabled bool `json:"enabled"`
	// AnonymizeAuditMessages redacts sensitive audit details when true.
	AnonymizeAuditMessages bool `json:"anonymizeAuditMessages,omitempty"`
	// SubscribedEvents lists event type patterns subscribed by this destination.
	SubscribedEvents []string `json:"subscribedEvents,omitempty"`
	// CircuitBreaker configures delivery circuit breaking.
	CircuitBreaker *LogStreamingCircuitBreaker `json:"circuitBreaker,omitempty"`

	// URL is the target webhook URI (when Type is "webhook").
	URL string `json:"url,omitempty"`
	// Method is the HTTP method for webhook delivery.
	Method string `json:"method,omitempty"`
	// SendHeaders enables sending custom headers.
	SendHeaders bool `json:"sendHeaders,omitempty"`
	// SpecifyHeaders selects how headers are specified.
	SpecifyHeaders string `json:"specifyHeaders,omitempty"`
	// HeaderParameters holds structured custom headers.
	HeaderParameters *LogStreamingParameterList `json:"headerParameters,omitempty"`
	// JSONHeaders holds raw JSON header definitions (stored as [Secret] because
	// headers often include Authorization tokens).
	JSONHeaders Secret `json:"jsonHeaders,omitzero"`
	// SendQuery enables sending custom query parameters.
	SendQuery bool `json:"sendQuery,omitempty"`
	// SpecifyQuery selects how query parameters are specified.
	SpecifyQuery string `json:"specifyQuery,omitempty"`
	// QueryParameters holds structured custom query parameters.
	QueryParameters *LogStreamingParameterList `json:"queryParameters,omitempty"`
	// JSONQuery holds raw JSON query parameter definitions.
	JSONQuery string `json:"jsonQuery,omitempty"`
	// Options configures HTTP transport behavior for webhook delivery.
	Options *LogStreamingWebhookOptions `json:"options,omitempty"`

	// Host is the syslog server hostname (when Type is "syslog").
	Host string `json:"host,omitempty"`
	// Port is the syslog server port.
	Port int `json:"port,omitempty"`
	// Protocol is "udp", "tcp", or "tls".
	Protocol string `json:"protocol,omitempty"`
	// Facility is the numeric syslog facility code.
	Facility int `json:"facility,omitempty"`
	// AppName is the syslog application name (app_name).
	AppName string `json:"app_name,omitempty"`
	// TLSCA holds the CA certificate PEM for TLS syslog.
	TLSCA string `json:"tlsCa,omitempty"`

	// DSN is the Sentry DSN URI stored as [Secret] (when Type is "sentry").
	DSN Secret `json:"dsn,omitzero"`
}
```

LogStreamingDestination represents a webhook, syslog, or Sentry log
streaming destination (Enterprise). Type selects the destination kind
("webhook", "syslog", or "sentry").

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique destination identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is "webhook", "syslog", or "sentry".
- `Label` (`string`) — tag ``json:"label"``: Label is the human-readable destination label.
- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled enables or disables event delivery to this destination.
- `AnonymizeAuditMessages` (`bool`) — tag ``json:"anonymizeAuditMessages,omitempty"``: AnonymizeAuditMessages redacts sensitive audit details when true.
- `SubscribedEvents` (`[]string`) — tag ``json:"subscribedEvents,omitempty"``: SubscribedEvents lists event type patterns subscribed by this destination.
- `CircuitBreaker` (`*LogStreamingCircuitBreaker`) — tag ``json:"circuitBreaker,omitempty"``: CircuitBreaker configures delivery circuit breaking.
- `URL` (`string`) — tag ``json:"url,omitempty"``: URL is the target webhook URI (when Type is "webhook").
- `Method` (`string`) — tag ``json:"method,omitempty"``: Method is the HTTP method for webhook delivery.
- `SendHeaders` (`bool`) — tag ``json:"sendHeaders,omitempty"``: SendHeaders enables sending custom headers.
- `SpecifyHeaders` (`string`) — tag ``json:"specifyHeaders,omitempty"``: SpecifyHeaders selects how headers are specified.
- `HeaderParameters` (`*LogStreamingParameterList`) — tag ``json:"headerParameters,omitempty"``: HeaderParameters holds structured custom headers.
- `JSONHeaders` (`Secret`) — tag ``json:"jsonHeaders,omitzero"``: JSONHeaders holds raw JSON header definitions (stored as [Secret] because
- `SendQuery` (`bool`) — tag ``json:"sendQuery,omitempty"``: SendQuery enables sending custom query parameters.
- `SpecifyQuery` (`string`) — tag ``json:"specifyQuery,omitempty"``: SpecifyQuery selects how query parameters are specified.
- `QueryParameters` (`*LogStreamingParameterList`) — tag ``json:"queryParameters,omitempty"``: QueryParameters holds structured custom query parameters.
- `JSONQuery` (`string`) — tag ``json:"jsonQuery,omitempty"``: JSONQuery holds raw JSON query parameter definitions.
- `Options` (`*LogStreamingWebhookOptions`) — tag ``json:"options,omitempty"``: Options configures HTTP transport behavior for webhook delivery.
- `Host` (`string`) — tag ``json:"host,omitempty"``: Host is the syslog server hostname (when Type is "syslog").
- `Port` (`int`) — tag ``json:"port,omitempty"``: Port is the syslog server port.
- `Protocol` (`string`) — tag ``json:"protocol,omitempty"``: Protocol is "udp", "tcp", or "tls".
- `Facility` (`int`) — tag ``json:"facility,omitempty"``: Facility is the numeric syslog facility code.
- `AppName` (`string`) — tag ``json:"app_name,omitempty"``: AppName is the syslog application name (app_name).
- `TLSCA` (`string`) — tag ``json:"tlsCa,omitempty"``: TLSCA holds the CA certificate PEM for TLS syslog.
- `DSN` (`Secret`) — tag ``json:"dsn,omitzero"``: DSN is the Sentry DSN URI stored as [Secret] (when Type is "sentry").

#### `type LogStreamingDestinationsResponse` (struct)

```go
type LogStreamingDestinationsResponse struct {
	// Data holds the configured log streaming destinations.
	Data []LogStreamingDestination `json:"data"`
}
```

LogStreamingDestinationsResponse wraps the list of configured log streaming
destinations.

**Campos:**

- `Data` (`[]LogStreamingDestination`) — tag ``json:"data"``: Data holds the configured log streaming destinations.

#### `type LogStreamingEventTypesResponse` (struct)

```go
type LogStreamingEventTypesResponse struct {
	// Data holds all supported log streaming event type identifiers.
	Data []string `json:"data"`
}
```

LogStreamingEventTypesResponse is returned by
[SettingsService.ListLogStreamingEventTypes].

**Campos:**

- `Data` (`[]string`) — tag ``json:"data"``: Data holds all supported log streaming event type identifiers.

#### `type LogStreamingParameter` (struct)

```go
type LogStreamingParameter struct {
	// Name is the parameter name.
	Name string `json:"name"`
	// Value is the parameter value (string, number, boolean, or null).
	Value any `json:"value"`
}
```

LogStreamingParameter represents one header or query parameter entry on a
webhook log streaming destination.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the parameter name.
- `Value` (`any`) — tag ``json:"value"``: Value is the parameter value (string, number, boolean, or null).

#### `type LogStreamingParameterList` (struct)

```go
type LogStreamingParameterList struct {
	// Parameters holds the parameter list.
	Parameters []LogStreamingParameter `json:"parameters,omitempty"`
}
```

LogStreamingParameterList wraps a list of [LogStreamingParameter] entries.

**Campos:**

- `Parameters` (`[]LogStreamingParameter`) — tag ``json:"parameters,omitempty"``: Parameters holds the parameter list.

#### `type LogStreamingProxyConfig` (struct)

```go
type LogStreamingProxyConfig struct {
	// Protocol is "http" or "https".
	Protocol string `json:"protocol,omitempty"`
	// Host is the proxy hostname.
	Host string `json:"host,omitempty"`
	// Port is the proxy port number.
	Port int `json:"port,omitempty"`
}
```

LogStreamingProxyConfig configures proxy settings inside
[LogStreamingWebhookOptions].

**Campos:**

- `Protocol` (`string`) — tag ``json:"protocol,omitempty"``: Protocol is "http" or "https".
- `Host` (`string`) — tag ``json:"host,omitempty"``: Host is the proxy hostname.
- `Port` (`int`) — tag ``json:"port,omitempty"``: Port is the proxy port number.

#### `type LogStreamingProxyWrapper` (struct)

```go
type LogStreamingProxyWrapper struct {
	// Proxy holds the proxy configuration.
	Proxy *LogStreamingProxyConfig `json:"proxy,omitempty"`
}
```

LogStreamingProxyWrapper wraps [LogStreamingProxyConfig] to match the n8n
nested proxy schema.

**Campos:**

- `Proxy` (`*LogStreamingProxyConfig`) — tag ``json:"proxy,omitempty"``: Proxy holds the proxy configuration.

#### `type LogStreamingRedirectConfig` (struct)

```go
type LogStreamingRedirectConfig struct {
	// FollowRedirects enables following HTTP redirects.
	FollowRedirects bool `json:"followRedirects,omitempty"`
	// MaxRedirects sets the maximum redirect hops.
	MaxRedirects int `json:"maxRedirects,omitempty"`
}
```

LogStreamingRedirectConfig configures redirect settings inside
[LogStreamingWebhookOptions].

**Campos:**

- `FollowRedirects` (`bool`) — tag ``json:"followRedirects,omitempty"``: FollowRedirects enables following HTTP redirects.
- `MaxRedirects` (`int`) — tag ``json:"maxRedirects,omitempty"``: MaxRedirects sets the maximum redirect hops.

#### `type LogStreamingRedirectWrapper` (struct)

```go
type LogStreamingRedirectWrapper struct {
	// Redirect holds the redirect configuration.
	Redirect *LogStreamingRedirectConfig `json:"redirect,omitempty"`
}
```

LogStreamingRedirectWrapper wraps [LogStreamingRedirectConfig] to match the
n8n nested redirect schema.

**Campos:**

- `Redirect` (`*LogStreamingRedirectConfig`) — tag ``json:"redirect,omitempty"``: Redirect holds the redirect configuration.

#### `type LogStreamingSocketConfig` (struct)

```go
type LogStreamingSocketConfig struct {
	// KeepAlive enables HTTP keep-alive connections.
	KeepAlive bool `json:"keepAlive,omitempty"`
	// MaxSockets sets the maximum concurrent sockets.
	MaxSockets int `json:"maxSockets,omitempty"`
	// MaxFreeSockets sets the maximum idle sockets kept open.
	MaxFreeSockets int `json:"maxFreeSockets,omitempty"`
}
```

LogStreamingSocketConfig configures HTTP socket pooling for webhook log
streaming.

**Campos:**

- `KeepAlive` (`bool`) — tag ``json:"keepAlive,omitempty"``: KeepAlive enables HTTP keep-alive connections.
- `MaxSockets` (`int`) — tag ``json:"maxSockets,omitempty"``: MaxSockets sets the maximum concurrent sockets.
- `MaxFreeSockets` (`int`) — tag ``json:"maxFreeSockets,omitempty"``: MaxFreeSockets sets the maximum idle sockets kept open.

#### `type LogStreamingTestResult` (struct)

```go
type LogStreamingTestResult struct {
	// Success reports whether the test event was delivered successfully.
	Success bool `json:"success"`
}
```

LogStreamingTestResult is returned by
[SettingsService.TestLogStreamingDestination].

**Campos:**

- `Success` (`bool`) — tag ``json:"success"``: Success reports whether the test event was delivered successfully.

#### `type LogStreamingWebhookOptions` (struct)

```go
type LogStreamingWebhookOptions struct {
	// AllowUnauthorizedCerts permits self-signed certificates when true.
	AllowUnauthorizedCerts bool `json:"allowUnauthorizedCerts,omitempty"`
	// Timeout sets the request timeout in milliseconds.
	Timeout int `json:"timeout,omitempty"`
	// QueryParameterArrays formats array query parameters ("indices", "brackets", "repeat").
	QueryParameterArrays string `json:"queryParameterArrays,omitempty"`
	// Proxy configures an optional HTTP proxy.
	Proxy *LogStreamingProxyWrapper `json:"proxy,omitempty"`
	// Redirect configures redirect handling.
	Redirect *LogStreamingRedirectWrapper `json:"redirect,omitempty"`
	// Socket configures HTTP socket pooling.
	Socket *LogStreamingSocketConfig `json:"socket,omitempty"`
}
```

LogStreamingWebhookOptions configures HTTP transport options for webhook log
streaming destinations.

**Campos:**

- `AllowUnauthorizedCerts` (`bool`) — tag ``json:"allowUnauthorizedCerts,omitempty"``: AllowUnauthorizedCerts permits self-signed certificates when true.
- `Timeout` (`int`) — tag ``json:"timeout,omitempty"``: Timeout sets the request timeout in milliseconds.
- `QueryParameterArrays` (`string`) — tag ``json:"queryParameterArrays,omitempty"``: QueryParameterArrays formats array query parameters ("indices", "brackets", "repeat").
- `Proxy` (`*LogStreamingProxyWrapper`) — tag ``json:"proxy,omitempty"``: Proxy configures an optional HTTP proxy.
- `Redirect` (`*LogStreamingRedirectWrapper`) — tag ``json:"redirect,omitempty"``: Redirect configures redirect handling.
- `Socket` (`*LogStreamingSocketConfig`) — tag ``json:"socket,omitempty"``: Socket configures HTTP socket pooling.

#### `type MultipartFile` (struct)

```go
type MultipartFile struct {
	// FieldName is the multipart form field name (for example, "package" or "file").
	FieldName string
	// FileName is the filename sent in Content-Disposition. Control characters
	// are rejected.
	FileName string
	// ContentType is the optional MIME media type (default "application/octet-stream").
	// Validated with [mime.ParseMediaType]; control characters and CR/LF are rejected.
	ContentType string
	// Reader streams the file bytes. Must be non-nil.
	Reader io.Reader
}
```

MultipartFile represents a binary file streamed as a multipart/form-data
field. Callers remain responsible for closing Reader if it implements
[io.Closer]; after the call is canceled, Reader must not be reused.

**Campos:**

- `FieldName` (`string`): FieldName is the multipart form field name (for example, "package" or "file").
- `FileName` (`string`): FileName is the filename sent in Content-Disposition. Control characters
- `ContentType` (`string`): ContentType is the optional MIME media type (default "application/octet-stream").
- `Reader` (`io.Reader`): Reader streams the file bytes. Must be non-nil.

#### `type NodeCustomTelemetryTags` (struct)

```go
type NodeCustomTelemetryTags struct {
	// Tag holds the list of tag values for the node.
	Tag []string `json:"tag,omitempty"`
}
```

NodeCustomTelemetryTags represents custom telemetry tags attached to a
workflow node.

**Campos:**

- `Tag` (`[]string`) — tag ``json:"tag,omitempty"``: Tag holds the list of tag values for the node.

#### `type Nullable` (struct)

```go
type Nullable[T any] struct {
	// Val holds the concrete value when Set is true and IsNull is false.
	Val T
	// Set reports whether the field was explicitly provided.
	Set bool
	// IsNull reports whether the field was explicitly set to JSON null.
	IsNull bool
}
```

Nullable represents an optional JSON field that distinguishes between three
states: unset (omitted from JSON when tagged with omitzero), explicit null,
and a concrete value of type T.

**Campos:**

- `Val` (`T`): Val holds the concrete value when Set is true and IsNull is false.
- `Set` (`bool`): Set reports whether the field was explicitly provided.
- `IsNull` (`bool`): IsNull reports whether the field was explicitly set to JSON null.

**Construtores:**

```go
func Null[T any]() Nullable[T]
```

- **Retornos:** `Nullable[T]`

Null returns a [Nullable] explicitly set to JSON null.

```go
func Value[T any](v T) Nullable[T]
```

- **Parâmetros:** `v T`
- **Retornos:** `Nullable[T]`

Value returns a [Nullable] holding v.

**Métodos:**

```go
func (n Nullable[T]) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether n is unset, allowing encoding/json with the omitzero
tag to omit unset fields while still encoding explicit null or zero values.

```go
func (n Nullable[T]) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes n as JSON null when IsNull is true or unset, and
otherwise marshals Val.

```go
func (n *Nullable[T]) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes JSON null into an explicit null [Nullable], or decodes
any other JSON value into Val.

#### `type OIDCConfiguration` (struct)

```go
type OIDCConfiguration struct {
	// LoginEnabled enables OIDC login.
	LoginEnabled bool `json:"loginEnabled"`
	// ClientID is the OIDC client identifier.
	ClientID string `json:"clientId,omitempty"`
	// ClientSecret is the OIDC client secret stored as [Secret].
	ClientSecret Secret `json:"clientSecret,omitzero"`
	// DiscoveryEndpoint is the OIDC discovery document URI.
	DiscoveryEndpoint string `json:"discoveryEndpoint,omitempty"`
	// AdditionalScopes lists space-separated extra OIDC scopes.
	AdditionalScopes string `json:"additionalScopes,omitempty"`
	// AuthenticationContextClassReference lists requested acr_values.
	AuthenticationContextClassReference []string `json:"authenticationContextClassReference,omitempty"`
	// EmailVerifiedRequired requires the email_verified claim to be true.
	EmailVerifiedRequired bool `json:"emailVerifiedRequired,omitempty"`
	// Prompt sets the OIDC prompt parameter ("none", "login", "consent", "select_account", "create").
	Prompt string `json:"prompt,omitempty"`
	// RPInitiatedLogoutEnabled enables RP-initiated OIDC logout.
	RPInitiatedLogoutEnabled bool `json:"rpInitiatedLogoutEnabled,omitempty"`
}
```

OIDCConfiguration holds OpenID Connect SSO settings (Enterprise).
ClientSecret uses [Secret] so it is never logged or leaked in errors.

**Campos:**

- `LoginEnabled` (`bool`) — tag ``json:"loginEnabled"``: LoginEnabled enables OIDC login.
- `ClientID` (`string`) — tag ``json:"clientId,omitempty"``: ClientID is the OIDC client identifier.
- `ClientSecret` (`Secret`) — tag ``json:"clientSecret,omitzero"``: ClientSecret is the OIDC client secret stored as [Secret].
- `DiscoveryEndpoint` (`string`) — tag ``json:"discoveryEndpoint,omitempty"``: DiscoveryEndpoint is the OIDC discovery document URI.
- `AdditionalScopes` (`string`) — tag ``json:"additionalScopes,omitempty"``: AdditionalScopes lists space-separated extra OIDC scopes.
- `AuthenticationContextClassReference` (`[]string`) — tag ``json:"authenticationContextClassReference,omitempty"``: AuthenticationContextClassReference lists requested acr_values.
- `EmailVerifiedRequired` (`bool`) — tag ``json:"emailVerifiedRequired,omitempty"``: EmailVerifiedRequired requires the email_verified claim to be true.
- `Prompt` (`string`) — tag ``json:"prompt,omitempty"``: Prompt sets the OIDC prompt parameter ("none", "login", "consent", "select_account", "create").
- `RPInitiatedLogoutEnabled` (`bool`) — tag ``json:"rpInitiatedLogoutEnabled,omitempty"``: RPInitiatedLogoutEnabled enables RP-initiated OIDC logout.

#### `type OTelSettings` (struct)

```go
type OTelSettings struct {
	// Enabled enables or disables OpenTelemetry tracing.
	Enabled bool `json:"enabled"`
	// ExporterEndpoint is the OTLP collector endpoint URI.
	ExporterEndpoint string `json:"exporterEndpoint,omitempty"`
	// ExporterHeaders holds optional OTLP headers (stored as [Secret]).
	ExporterHeaders Secret `json:"exporterHeaders,omitzero"`
	// ExporterProtocol is "http/protobuf" or "grpc".
	ExporterProtocol string `json:"exporterProtocol,omitempty"`
	// ExporterServiceName is the OpenTelemetry service.name attribute.
	ExporterServiceName string `json:"exporterServiceName,omitempty"`
	// ExporterTracingPath is the HTTP path for OTLP trace exports.
	ExporterTracingPath string `json:"exporterTracingPath,omitempty"`
	// StartupConnectivityTimeoutMs is the startup connectivity check timeout in milliseconds.
	StartupConnectivityTimeoutMs int `json:"startupConnectivityTimeoutMs,omitempty"`
	// TracesSampleRate is the trace sampling ratio (0.0 to 1.0).
	TracesSampleRate float64 `json:"tracesSampleRate,omitempty"`
	// EmitNodeStartSpan emits a span when each node starts.
	EmitNodeStartSpan bool `json:"emitNodeStartSpan,omitempty"`
	// EmitWorkflowStartSpan emits a span when each workflow starts.
	EmitWorkflowStartSpan bool `json:"emitWorkflowStartSpan,omitempty"`
	// IncludeNodeSpans includes per-node spans in exported traces.
	IncludeNodeSpans bool `json:"includeNodeSpans,omitempty"`
	// InjectOutbound injects W3C trace context into outbound HTTP requests.
	InjectOutbound bool `json:"injectOutbound,omitempty"`
	// ProductionExecutionsOnly limits tracing to production executions.
	ProductionExecutionsOnly bool `json:"productionExecutionsOnly,omitempty"`
}
```

OTelSettings configures OpenTelemetry trace exporting (Enterprise).
ExporterHeaders uses [Secret] because it often carries authentication tokens.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled enables or disables OpenTelemetry tracing.
- `ExporterEndpoint` (`string`) — tag ``json:"exporterEndpoint,omitempty"``: ExporterEndpoint is the OTLP collector endpoint URI.
- `ExporterHeaders` (`Secret`) — tag ``json:"exporterHeaders,omitzero"``: ExporterHeaders holds optional OTLP headers (stored as [Secret]).
- `ExporterProtocol` (`string`) — tag ``json:"exporterProtocol,omitempty"``: ExporterProtocol is "http/protobuf" or "grpc".
- `ExporterServiceName` (`string`) — tag ``json:"exporterServiceName,omitempty"``: ExporterServiceName is the OpenTelemetry service.name attribute.
- `ExporterTracingPath` (`string`) — tag ``json:"exporterTracingPath,omitempty"``: ExporterTracingPath is the HTTP path for OTLP trace exports.
- `StartupConnectivityTimeoutMs` (`int`) — tag ``json:"startupConnectivityTimeoutMs,omitempty"``: StartupConnectivityTimeoutMs is the startup connectivity check timeout in milliseconds.
- `TracesSampleRate` (`float64`) — tag ``json:"tracesSampleRate,omitempty"``: TracesSampleRate is the trace sampling ratio (0.0 to 1.0).
- `EmitNodeStartSpan` (`bool`) — tag ``json:"emitNodeStartSpan,omitempty"``: EmitNodeStartSpan emits a span when each node starts.
- `EmitWorkflowStartSpan` (`bool`) — tag ``json:"emitWorkflowStartSpan,omitempty"``: EmitWorkflowStartSpan emits a span when each workflow starts.
- `IncludeNodeSpans` (`bool`) — tag ``json:"includeNodeSpans,omitempty"``: IncludeNodeSpans includes per-node spans in exported traces.
- `InjectOutbound` (`bool`) — tag ``json:"injectOutbound,omitempty"``: InjectOutbound injects W3C trace context into outbound HTTP requests.
- `ProductionExecutionsOnly` (`bool`) — tag ``json:"productionExecutionsOnly,omitempty"``: ProductionExecutionsOnly limits tracing to production executions.

#### `type OTelTestTraceRequest` (struct)

```go
type OTelTestTraceRequest struct {
	// ExporterEndpoint is the OTLP collector endpoint URI.
	ExporterEndpoint string `json:"exporterEndpoint"`
	// ExporterHeaders holds optional OTLP headers (stored as [Secret]).
	ExporterHeaders Secret `json:"exporterHeaders,omitzero"`
	// ExporterProtocol is "http/protobuf" or "grpc".
	ExporterProtocol string `json:"exporterProtocol,omitempty"`
	// ExporterServiceName is the OpenTelemetry service.name attribute.
	ExporterServiceName string `json:"exporterServiceName,omitempty"`
	// ExporterTracingPath is the HTTP path for OTLP trace exports.
	ExporterTracingPath string `json:"exporterTracingPath,omitempty"`
	// StartupConnectivityTimeoutMs is the connectivity timeout in milliseconds.
	StartupConnectivityTimeoutMs int `json:"startupConnectivityTimeoutMs,omitempty"`
}
```

OTelTestTraceRequest holds parameters for [SettingsService.TestOTelTrace].

**Campos:**

- `ExporterEndpoint` (`string`) — tag ``json:"exporterEndpoint"``: ExporterEndpoint is the OTLP collector endpoint URI.
- `ExporterHeaders` (`Secret`) — tag ``json:"exporterHeaders,omitzero"``: ExporterHeaders holds optional OTLP headers (stored as [Secret]).
- `ExporterProtocol` (`string`) — tag ``json:"exporterProtocol,omitempty"``: ExporterProtocol is "http/protobuf" or "grpc".
- `ExporterServiceName` (`string`) — tag ``json:"exporterServiceName,omitempty"``: ExporterServiceName is the OpenTelemetry service.name attribute.
- `ExporterTracingPath` (`string`) — tag ``json:"exporterTracingPath,omitempty"``: ExporterTracingPath is the HTTP path for OTLP trace exports.
- `StartupConnectivityTimeoutMs` (`int`) — tag ``json:"startupConnectivityTimeoutMs,omitempty"``: StartupConnectivityTimeoutMs is the connectivity timeout in milliseconds.

#### `type OTelTestTraceResult` (struct)

```go
type OTelTestTraceResult struct {
	// Success reports whether the test trace was accepted.
	Success bool `json:"success"`
	// Error holds any error detail when Success is false.
	Error string `json:"error,omitempty"`
}
```

OTelTestTraceResult is returned by [SettingsService.TestOTelTrace].

**Campos:**

- `Success` (`bool`) — tag ``json:"success"``: Success reports whether the test trace was accepted.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error holds any error detail when Success is false.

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

WithAPIKey configures Public API authentication using the X-N8N-API-KEY
header. This key is sent only to Public API endpoints and never to webhooks.

```go
func WithAllowInsecureHTTP() Option
```

- **Retornos:** `Option`

WithAllowInsecureHTTP permits plain http:// URLs for non-loopback hosts in
[WithBaseURL] and [WithWebhookBaseURL]. Use this only for self-hosted n8n
instances reachable over a private or internal network.

```go
func WithAuth(auth Authenticator) Option
```

- **Parâmetros:** `auth Authenticator`
- **Retornos:** `Option`

WithAuth sets the [Authenticator] applied to every outgoing Public API
request attempt. It is never applied to webhook calls.

```go
func WithBaseURL(rawURL string) Option
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `Option`

WithBaseURL sets the base URL of the n8n instance (for example,
"https://n8n.example.com" or "https://ops.example.com/n8n"). Any custom
subpath is preserved, and a trailing "/api/v1" suffix is stripped
automatically so Public API calls target "<instance>/api/v1/..." while
webhooks target "<instance>/webhook/...".

Only HTTPS URLs are accepted by default, except for loopback addresses
(localhost, 127.0.0.0/8, ::1). Pass [WithAllowInsecureHTTP] for internal
network instances reachable only over plain HTTP. Userinfo, query strings,
and fragments are rejected.

```go
func WithBearerToken(token Secret) Option
```

- **Parâmetros:** `token Secret`
- **Retornos:** `Option`

WithBearerToken configures Public API authentication using an Authorization
Bearer JWT token. This token is sent only to Public API endpoints and never
to webhooks.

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

WithHeader adds a default header sent on every outgoing Public API request.
It rejects invalid header names or values as well as Authorization,
X-N8N-API-KEY, Host, and Content-Length.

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

WithRetry configures the [RetryPolicy] used for transient Public API failures.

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

WithUserAgent overrides the default User-Agent header ("n8n-sdk-go/<Version>").

```go
func WithWebhookBaseURL(rawURL string) Option
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `Option`

WithWebhookBaseURL sets a separate base URL for webhook calls (for example,
when an n8n deployment exposes WEBHOOK_URL on a dedicated host). It obeys
the same HTTPS, loopback, and [WithAllowInsecureHTTP] rules as [WithBaseURL].

```go
func WithWebhookPath(path string) Option
```

- **Parâmetros:** `path string`
- **Retornos:** `Option`

WithWebhookPath overrides the path prefix for production webhooks (matching
N8N_ENDPOINT_WEBHOOK, default "webhook").

```go
func WithWebhookTestPath(path string) Option
```

- **Parâmetros:** `path string`
- **Retornos:** `Option`

WithWebhookTestPath overrides the path prefix for test webhooks (matching
N8N_ENDPOINT_WEBHOOK_TEST, default "webhook-test").

```go
func WithWebhookWaitingPath(path string) Option
```

- **Parâmetros:** `path string`
- **Retornos:** `Option`

WithWebhookWaitingPath overrides the path prefix for waiting webhooks
(matching N8N_ENDPOINT_WEBHOOK_WAIT, default "webhook-waiting").

#### `type PackageExportOptions` (struct)

```go
type PackageExportOptions struct {
	// MaxBytes overrides the maximum gzip archive size in bytes (defaults to
	// the client's maxResponseBytes).
	MaxBytes int64
	// IdleTimeout sets the per-read inactivity timeout for downloading the
	// archive (defaults to 30s).
	IdleTimeout time.Duration
	// CallOptions are per-call options such as [WithIdempotencyKey].
	CallOptions []CallOption
}
```

PackageExportOptions configures streaming download limits for
[PackagesService.Export].

**Campos:**

- `MaxBytes` (`int64`): MaxBytes overrides the maximum gzip archive size in bytes (defaults to
- `IdleTimeout` (`time.Duration`): IdleTimeout sets the per-read inactivity timeout for downloading the
- `CallOptions` (`[]CallOption`): CallOptions are per-call options such as [WithIdempotencyKey].

#### `type PackageExportRequest` (struct)

```go
type PackageExportRequest struct {
	// WorkflowIDs lists workflow IDs to export.
	WorkflowIDs []string `json:"workflowIds,omitempty"`
	// AgentIDs lists agent IDs to export.
	AgentIDs []string `json:"agentIds,omitempty"`
	// FolderIDs lists folder IDs to export.
	FolderIDs []string `json:"folderIds,omitempty"`
	// ProjectIDs lists project IDs to export.
	ProjectIDs []string `json:"projectIds,omitempty"`
	// SkillIDs lists skill IDs to export.
	SkillIDs []string `json:"skillIds,omitempty"`
	// PreferenceIDs lists AI preference UUIDs to export.
	PreferenceIDs []string `json:"preferenceIds,omitempty"`
	// IncludeArchived includes archived workflows when true.
	IncludeArchived *bool `json:"includeArchived,omitempty"`
	// IncludePreferences includes AI preferences when true.
	IncludePreferences *bool `json:"includePreferences,omitempty"`
	// IncludeSkills includes skills when true.
	IncludeSkills *bool `json:"includeSkills,omitempty"`
	// IncludeTags includes tags when true.
	IncludeTags *bool `json:"includeTags,omitempty"`
	// IncludeVariableValues includes variable values when true.
	IncludeVariableValues *bool `json:"includeVariableValues,omitempty"`
	// CredentialExportPolicy controls credential data export
	// ("expression-values-only", "expressions-and-settings", "no-values").
	CredentialExportPolicy string `json:"credentialExportPolicy,omitempty"`
	// DependencyPolicy controls dependency handling
	// ("fail", "reference-only", "include-in-package").
	DependencyPolicy string `json:"dependencyPolicy,omitempty"`
	// VersionPolicy selects which workflow versions are exported
	// ("published-strict", "prefer-published", "ignore-unpublished", "latest").
	VersionPolicy string `json:"versionPolicy,omitempty"`
}
```

PackageExportRequest holds parameters for [PackagesService.Export].

**Campos:**

- `WorkflowIDs` (`[]string`) — tag ``json:"workflowIds,omitempty"``: WorkflowIDs lists workflow IDs to export.
- `AgentIDs` (`[]string`) — tag ``json:"agentIds,omitempty"``: AgentIDs lists agent IDs to export.
- `FolderIDs` (`[]string`) — tag ``json:"folderIds,omitempty"``: FolderIDs lists folder IDs to export.
- `ProjectIDs` (`[]string`) — tag ``json:"projectIds,omitempty"``: ProjectIDs lists project IDs to export.
- `SkillIDs` (`[]string`) — tag ``json:"skillIds,omitempty"``: SkillIDs lists skill IDs to export.
- `PreferenceIDs` (`[]string`) — tag ``json:"preferenceIds,omitempty"``: PreferenceIDs lists AI preference UUIDs to export.
- `IncludeArchived` (`*bool`) — tag ``json:"includeArchived,omitempty"``: IncludeArchived includes archived workflows when true.
- `IncludePreferences` (`*bool`) — tag ``json:"includePreferences,omitempty"``: IncludePreferences includes AI preferences when true.
- `IncludeSkills` (`*bool`) — tag ``json:"includeSkills,omitempty"``: IncludeSkills includes skills when true.
- `IncludeTags` (`*bool`) — tag ``json:"includeTags,omitempty"``: IncludeTags includes tags when true.
- `IncludeVariableValues` (`*bool`) — tag ``json:"includeVariableValues,omitempty"``: IncludeVariableValues includes variable values when true.
- `CredentialExportPolicy` (`string`) — tag ``json:"credentialExportPolicy,omitempty"``: CredentialExportPolicy controls credential data export
- `DependencyPolicy` (`string`) — tag ``json:"dependencyPolicy,omitempty"``: DependencyPolicy controls dependency handling
- `VersionPolicy` (`string`) — tag ``json:"versionPolicy,omitempty"``: VersionPolicy selects which workflow versions are exported

#### `type PackageImportAgentChannel` (struct)

```go
type PackageImportAgentChannel struct {
	// Type is the channel type identifier.
	Type string `json:"type"`
	// Status is "reused" or "setup-required".
	Status string `json:"status"`
	// Reason explains why setup is required ("new-channel", "destination-draft").
	Reason string `json:"reason,omitempty"`
	// SetupURL links to the channel setup screen when Status is "setup-required".
	SetupURL string `json:"setupUrl,omitempty"`
}
```

PackageImportAgentChannel represents a channel status for an imported agent
(either "reused" or "setup-required").

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the channel type identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is "reused" or "setup-required".
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason explains why setup is required ("new-channel", "destination-draft").
- `SetupURL` (`string`) — tag ``json:"setupUrl,omitempty"``: SetupURL links to the channel setup screen when Status is "setup-required".

#### `type PackageImportAgentEntry` (struct)

```go
type PackageImportAgentEntry struct {
	// SourceAgentID is the agent ID in the source package.
	SourceAgentID string `json:"sourceAgentId"`
	// LocalID is the agent ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the agent display name.
	Name string `json:"name"`
	// ProjectID is the destination project identifier.
	ProjectID string `json:"projectId"`
	// ActiveVersionID is the active version identifier after import, if any.
	ActiveVersionID string `json:"activeVersionId,omitempty"`
	// Status is the import outcome ("created", "updated", "skipped").
	Status string `json:"status"`
	// Channels lists channel binding statuses for the imported agent.
	Channels []PackageImportAgentChannel `json:"channels,omitempty"`
	// SkillRefs lists skill references attached to the imported agent.
	SkillRefs []PackageImportSkillRef `json:"skillRefs,omitempty"`
	// Publishing holds the post-import publishing status.
	Publishing *PackageImportPublishingStatus `json:"publishing,omitempty"`
}
```

PackageImportAgentEntry summarizes one agent imported from a package.

**Campos:**

- `SourceAgentID` (`string`) — tag ``json:"sourceAgentId"``: SourceAgentID is the agent ID in the source package.
- `LocalID` (`string`) — tag ``json:"localId"``: LocalID is the agent ID on the target instance.
- `Name` (`string`) — tag ``json:"name"``: Name is the agent display name.
- `ProjectID` (`string`) — tag ``json:"projectId"``: ProjectID is the destination project identifier.
- `ActiveVersionID` (`string`) — tag ``json:"activeVersionId,omitempty"``: ActiveVersionID is the active version identifier after import, if any.
- `Status` (`string`) — tag ``json:"status"``: Status is the import outcome ("created", "updated", "skipped").
- `Channels` (`[]PackageImportAgentChannel`) — tag ``json:"channels,omitempty"``: Channels lists channel binding statuses for the imported agent.
- `SkillRefs` (`[]PackageImportSkillRef`) — tag ``json:"skillRefs,omitempty"``: SkillRefs lists skill references attached to the imported agent.
- `Publishing` (`*PackageImportPublishingStatus`) — tag ``json:"publishing,omitempty"``: Publishing holds the post-import publishing status.

#### `type PackageImportBindings` (struct)

```go
type PackageImportBindings struct {
	// Agents maps source agent IDs to local agent IDs.
	Agents json.RawMessage `json:"agents,omitempty"`
	// Credentials maps source credential IDs to local credential IDs.
	Credentials json.RawMessage `json:"credentials,omitempty"`
	// Workflows maps source workflow IDs to local workflow IDs.
	Workflows json.RawMessage `json:"workflows,omitempty"`
}
```

PackageImportBindings holds source-to-target ID bindings created during
import.

**Campos:**

- `Agents` (`json.RawMessage`) — tag ``json:"agents,omitempty"``: Agents maps source agent IDs to local agent IDs.
- `Credentials` (`json.RawMessage`) — tag ``json:"credentials,omitempty"``: Credentials maps source credential IDs to local credential IDs.
- `Workflows` (`json.RawMessage`) — tag ``json:"workflows,omitempty"``: Workflows maps source workflow IDs to local workflow IDs.

#### `type PackageImportCounts` (struct)

```go
type PackageImportCounts struct {
	// Agents holds agent import counts.
	Agents *PackageImportEntityCounts `json:"agents,omitempty"`
	// Preferences holds preference import counts.
	Preferences *PackageImportEntityCounts `json:"preferences,omitempty"`
	// Skills holds skill import counts.
	Skills *PackageImportEntityCounts `json:"skills,omitempty"`
}
```

PackageImportCounts summarizes counts of imported agents, preferences, and
skills.

**Campos:**

- `Agents` (`*PackageImportEntityCounts`) — tag ``json:"agents,omitempty"``: Agents holds agent import counts.
- `Preferences` (`*PackageImportEntityCounts`) — tag ``json:"preferences,omitempty"``: Preferences holds preference import counts.
- `Skills` (`*PackageImportEntityCounts`) — tag ``json:"skills,omitempty"``: Skills holds skill import counts.

#### `type PackageImportCredentialsSummary` (struct)

```go
type PackageImportCredentialsSummary struct {
	// Matched lists matched credential IDs.
	Matched []string `json:"matched,omitempty"`
	// Seeded lists newly seeded credential IDs.
	Seeded []string `json:"seeded,omitempty"`
	// Stubbed lists stubbed credential IDs.
	Stubbed []string `json:"stubbed,omitempty"`
	// Updated lists updated credential IDs.
	Updated []string `json:"updated,omitempty"`
	// Incomplete lists incomplete credential IDs requiring configuration.
	Incomplete []string `json:"incomplete,omitempty"`
}
```

PackageImportCredentialsSummary summarizes credential resolution outcomes.

**Campos:**

- `Matched` (`[]string`) — tag ``json:"matched,omitempty"``: Matched lists matched credential IDs.
- `Seeded` (`[]string`) — tag ``json:"seeded,omitempty"``: Seeded lists newly seeded credential IDs.
- `Stubbed` (`[]string`) — tag ``json:"stubbed,omitempty"``: Stubbed lists stubbed credential IDs.
- `Updated` (`[]string`) — tag ``json:"updated,omitempty"``: Updated lists updated credential IDs.
- `Incomplete` (`[]string`) — tag ``json:"incomplete,omitempty"``: Incomplete lists incomplete credential IDs requiring configuration.

#### `type PackageImportDataTablesSummary` (struct)

```go
type PackageImportDataTablesSummary struct {
	// Created is the number of data tables created.
	Created int `json:"created,omitempty"`
	// Matched is the number of data tables matched.
	Matched int `json:"matched,omitempty"`
	// Updated is the number of data tables updated.
	Updated int `json:"updated,omitempty"`
}
```

PackageImportDataTablesSummary summarizes data table import counts.

**Campos:**

- `Created` (`int`) — tag ``json:"created,omitempty"``: Created is the number of data tables created.
- `Matched` (`int`) — tag ``json:"matched,omitempty"``: Matched is the number of data tables matched.
- `Updated` (`int`) — tag ``json:"updated,omitempty"``: Updated is the number of data tables updated.

#### `type PackageImportEntityCounts` (struct)

```go
type PackageImportEntityCounts struct {
	// Created is the count of newly created entities.
	Created int `json:"created,omitempty"`
	// Updated is the count of updated entities.
	Updated int `json:"updated,omitempty"`
	// Skipped is the count of skipped entities.
	Skipped int `json:"skipped,omitempty"`
	// Unchanged is the count of unchanged entities.
	Unchanged int `json:"unchanged,omitempty"`
	// Deleted is the count of deleted entities.
	Deleted int `json:"deleted,omitempty"`
	// Removed is the count of removed entities.
	Removed int `json:"removed,omitempty"`
}
```

PackageImportEntityCounts holds per-status counts for an imported entity
kind.

**Campos:**

- `Created` (`int`) — tag ``json:"created,omitempty"``: Created is the count of newly created entities.
- `Updated` (`int`) — tag ``json:"updated,omitempty"``: Updated is the count of updated entities.
- `Skipped` (`int`) — tag ``json:"skipped,omitempty"``: Skipped is the count of skipped entities.
- `Unchanged` (`int`) — tag ``json:"unchanged,omitempty"``: Unchanged is the count of unchanged entities.
- `Deleted` (`int`) — tag ``json:"deleted,omitempty"``: Deleted is the count of deleted entities.
- `Removed` (`int`) — tag ``json:"removed,omitempty"``: Removed is the count of removed entities.

#### `type PackageImportFolderEntry` (struct)

```go
type PackageImportFolderEntry struct {
	// SourceFolderID is the folder ID in the source package.
	SourceFolderID string `json:"sourceFolderId"`
	// LocalID is the folder ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the folder display name.
	Name string `json:"name"`
	// ParentFolderID is the destination parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// Status is the import outcome ("created", "skipped").
	Status string `json:"status"`
}
```

PackageImportFolderEntry summarizes one folder imported from a package.

**Campos:**

- `SourceFolderID` (`string`) — tag ``json:"sourceFolderId"``: SourceFolderID is the folder ID in the source package.
- `LocalID` (`string`) — tag ``json:"localId"``: LocalID is the folder ID on the target instance.
- `Name` (`string`) — tag ``json:"name"``: Name is the folder display name.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the destination parent folder identifier, if any.
- `Status` (`string`) — tag ``json:"status"``: Status is the import outcome ("created", "skipped").

#### `type PackageImportMetadata` (struct)

```go
type PackageImportMetadata struct {
	// SourceID is the source instance or package identifier.
	SourceID string `json:"sourceId"`
	// SourceN8nVersion is the n8n version that exported the package.
	SourceN8nVersion string `json:"sourceN8nVersion"`
}
```

PackageImportMetadata describes the source package imported by
[PackagesService.Import] or [PackagesService.ImportSelection].

**Campos:**

- `SourceID` (`string`) — tag ``json:"sourceId"``: SourceID is the source instance or package identifier.
- `SourceN8nVersion` (`string`) — tag ``json:"sourceN8nVersion"``: SourceN8nVersion is the n8n version that exported the package.

#### `type PackageImportPreferenceEntry` (struct)

```go
type PackageImportPreferenceEntry struct {
	// ID is the preference UUID.
	ID string `json:"id"`
	// Scope is "instance", "user", or "project".
	Scope string `json:"scope"`
	// ProjectID is set when Scope is "project".
	ProjectID string `json:"projectId,omitempty"`
	// Status is "created", "updated", "deleted", or "skipped".
	Status string `json:"status"`
}
```

PackageImportPreferenceEntry summarizes an imported AI preference.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the preference UUID.
- `Scope` (`string`) — tag ``json:"scope"``: Scope is "instance", "user", or "project".
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID is set when Scope is "project".
- `Status` (`string`) — tag ``json:"status"``: Status is "created", "updated", "deleted", or "skipped".

#### `type PackageImportProjectEntry` (struct)

```go
type PackageImportProjectEntry struct {
	// SourceProjectID is the project ID in the source package.
	SourceProjectID string `json:"sourceProjectId"`
	// LocalID is the project ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the project display name.
	Name string `json:"name"`
	// Status is the import outcome ("created", "updated", "skipped").
	Status string `json:"status"`
}
```

PackageImportProjectEntry summarizes one project imported from a package.

**Campos:**

- `SourceProjectID` (`string`) — tag ``json:"sourceProjectId"``: SourceProjectID is the project ID in the source package.
- `LocalID` (`string`) — tag ``json:"localId"``: LocalID is the project ID on the target instance.
- `Name` (`string`) — tag ``json:"name"``: Name is the project display name.
- `Status` (`string`) — tag ``json:"status"``: Status is the import outcome ("created", "updated", "skipped").

#### `type PackageImportPublishingStatus` (struct)

```go
type PackageImportPublishingStatus struct {
	// State is the publishing outcome ("published", "unpublished", "unchanged", "blocked", "failed").
	State string `json:"state"`
	// BlockedReason explains why publishing was blocked, if applicable.
	BlockedReason string `json:"blockedReason,omitempty"`
	// SkippedPublishReason explains why publishing was skipped, if applicable.
	SkippedPublishReason string `json:"skippedPublishReason,omitempty"`
	// Error holds any publishing error message.
	Error string `json:"error,omitempty"`
}
```

PackageImportPublishingStatus describes the publishing outcome of an
imported workflow or agent.

**Campos:**

- `State` (`string`) — tag ``json:"state"``: State is the publishing outcome ("published", "unpublished", "unchanged", "blocked", "failed").
- `BlockedReason` (`string`) — tag ``json:"blockedReason,omitempty"``: BlockedReason explains why publishing was blocked, if applicable.
- `SkippedPublishReason` (`string`) — tag ``json:"skippedPublishReason,omitempty"``: SkippedPublishReason explains why publishing was skipped, if applicable.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error holds any publishing error message.

#### `type PackageImportRemovedFolder` (struct)

```go
type PackageImportRemovedFolder struct {
	// FolderID is the removed folder identifier.
	FolderID string `json:"folderId"`
	// Name is the folder display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId"`
	// ParentFolderID is the parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
}
```

PackageImportRemovedFolder summarizes a folder removed during import.

**Campos:**

- `FolderID` (`string`) — tag ``json:"folderId"``: FolderID is the removed folder identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the folder display name.
- `ProjectID` (`string`) — tag ``json:"projectId"``: ProjectID is the owning project identifier.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the parent folder identifier, if any.

#### `type PackageImportRemovedWorkflow` (struct)

```go
type PackageImportRemovedWorkflow struct {
	// WorkflowID is the affected workflow identifier.
	WorkflowID string `json:"workflowId"`
	// Name is the workflow display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId"`
	// ParentFolderID is the parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// Deletion is "archived" or "deleted".
	Deletion string `json:"deletion"`
}
```

PackageImportRemovedWorkflow summarizes a workflow archived or deleted during
import.

**Campos:**

- `WorkflowID` (`string`) — tag ``json:"workflowId"``: WorkflowID is the affected workflow identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the workflow display name.
- `ProjectID` (`string`) — tag ``json:"projectId"``: ProjectID is the owning project identifier.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the parent folder identifier, if any.
- `Deletion` (`string`) — tag ``json:"deletion"``: Deletion is "archived" or "deleted".

#### `type PackageImportRequest` (struct)

```go
type PackageImportRequest struct {
	// Package streams the gzip package archive bytes.
	Package io.Reader
	// FileName is the filename sent in multipart Content-Disposition (default "package.tar.gz").
	FileName string
	// ContentType is the MIME type for the package part (default "application/gzip").
	ContentType string
	// IdleTimeout sets the per-read inactivity timeout during upload (defaults to 30s).
	IdleTimeout time.Duration
	// Bindings is an optional JSON object mapping source IDs to target IDs.
	Bindings string
	// ConflictPolicy controls workflow conflict resolution ("new-version", "fail", "skip").
	ConflictPolicy string
	// CredentialConflictPolicy controls credential conflicts ("keep-existing", "overwrite", "fail").
	CredentialConflictPolicy string
	// CredentialMatchingMode controls credential matching ("id-only", "name-and-type", "type-only").
	CredentialMatchingMode string
	// CredentialMissingMode controls missing credentials ("must-preexist", "create-stub", "create-with-values").
	CredentialMissingMode string
	// DataTableMatchingMode controls data table matching ("by-id").
	DataTableMatchingMode string
	// DataTableMissingMode controls missing data tables ("create", "must-preexist", "do-nothing").
	DataTableMissingMode string
	// DataTableSchemaConflictPolicy controls schema conflicts ("keep-existing", "fail", "overwrite", "overwrite-non-destructive").
	DataTableSchemaConflictPolicy string
	// DeletedPreferenceIDs is a JSON array of preference IDs to remove.
	DeletedPreferenceIDs string
	// DeletedSkillIDs is a JSON array of skill IDs to remove.
	DeletedSkillIDs string
	// FolderConflictPolicy controls folder conflicts ("merge", "fail", "overwrite").
	FolderConflictPolicy string
	// FolderID targets a specific destination folder.
	FolderID string
	// IDPolicy controls ID assignment ("source").
	IDPolicy string
	// MissingNodeTypeMode controls missing node types ("fail", "import-anyway").
	MissingNodeTypeMode string
	// OverwriteDeletionPolicy controls deletions ("archive", "hard-delete").
	OverwriteDeletionPolicy string
	// PreferenceConflictPolicy controls preference conflicts ("fail", "skip", "replace").
	PreferenceConflictPolicy string
	// ProjectConflictPolicy controls project conflicts ("merge", "fail", "overwrite").
	ProjectConflictPolicy string
	// ProjectID targets a specific destination project.
	ProjectID string
	// PublishingPolicy controls post-import publishing ("preserve-published-state", "match-source", "publish-all", "unpublish-all").
	PublishingPolicy string
	// SkillIDs filters which skills to import.
	SkillIDs string
	// TagConflictPolicy controls tag conflicts ("skip", "fail", "rename").
	TagConflictPolicy string
	// TagMissingMode controls missing tags ("create", "do-nothing").
	TagMissingMode string
	// VariableConflictPolicy controls variable conflicts ("keep-existing", "overwrite", "fail").
	VariableConflictPolicy string
	// VariableMissingMode controls missing variables ("do-nothing", "must-preexist", "create-stub", "create-with-value").
	VariableMissingMode string
	// VariableParentPolicy controls variable scope ("project", "global").
	VariableParentPolicy string
}
```

PackageImportRequest holds parameters for [PackagesService.Import].
Callers remain responsible for closing Package if it implements [io.Closer];
after cancellation, Package must not be reused.

**Campos:**

- `Package` (`io.Reader`): Package streams the gzip package archive bytes.
- `FileName` (`string`): FileName is the filename sent in multipart Content-Disposition (default "package.tar.gz").
- `ContentType` (`string`): ContentType is the MIME type for the package part (default "application/gzip").
- `IdleTimeout` (`time.Duration`): IdleTimeout sets the per-read inactivity timeout during upload (defaults to 30s).
- `Bindings` (`string`): Bindings is an optional JSON object mapping source IDs to target IDs.
- `ConflictPolicy` (`string`): ConflictPolicy controls workflow conflict resolution ("new-version", "fail", "skip").
- `CredentialConflictPolicy` (`string`): CredentialConflictPolicy controls credential conflicts ("keep-existing", "overwrite", "fail").
- `CredentialMatchingMode` (`string`): CredentialMatchingMode controls credential matching ("id-only", "name-and-type", "type-only").
- `CredentialMissingMode` (`string`): CredentialMissingMode controls missing credentials ("must-preexist", "create-stub", "create-with-values").
- `DataTableMatchingMode` (`string`): DataTableMatchingMode controls data table matching ("by-id").
- `DataTableMissingMode` (`string`): DataTableMissingMode controls missing data tables ("create", "must-preexist", "do-nothing").
- `DataTableSchemaConflictPolicy` (`string`): DataTableSchemaConflictPolicy controls schema conflicts ("keep-existing", "fail", "overwrite", "overwrite-non-destructive").
- `DeletedPreferenceIDs` (`string`): DeletedPreferenceIDs is a JSON array of preference IDs to remove.
- `DeletedSkillIDs` (`string`): DeletedSkillIDs is a JSON array of skill IDs to remove.
- `FolderConflictPolicy` (`string`): FolderConflictPolicy controls folder conflicts ("merge", "fail", "overwrite").
- `FolderID` (`string`): FolderID targets a specific destination folder.
- `IDPolicy` (`string`): IDPolicy controls ID assignment ("source").
- `MissingNodeTypeMode` (`string`): MissingNodeTypeMode controls missing node types ("fail", "import-anyway").
- `OverwriteDeletionPolicy` (`string`): OverwriteDeletionPolicy controls deletions ("archive", "hard-delete").
- `PreferenceConflictPolicy` (`string`): PreferenceConflictPolicy controls preference conflicts ("fail", "skip", "replace").
- `ProjectConflictPolicy` (`string`): ProjectConflictPolicy controls project conflicts ("merge", "fail", "overwrite").
- `ProjectID` (`string`): ProjectID targets a specific destination project.
- `PublishingPolicy` (`string`): PublishingPolicy controls post-import publishing ("preserve-published-state", "match-source", "publish-all", "unpublish-all").
- `SkillIDs` (`string`): SkillIDs filters which skills to import.
- `TagConflictPolicy` (`string`): TagConflictPolicy controls tag conflicts ("skip", "fail", "rename").
- `TagMissingMode` (`string`): TagMissingMode controls missing tags ("create", "do-nothing").
- `VariableConflictPolicy` (`string`): VariableConflictPolicy controls variable conflicts ("keep-existing", "overwrite", "fail").
- `VariableMissingMode` (`string`): VariableMissingMode controls missing variables ("do-nothing", "must-preexist", "create-stub", "create-with-value").
- `VariableParentPolicy` (`string`): VariableParentPolicy controls variable scope ("project", "global").

#### `type PackageImportResult` (struct)

```go
type PackageImportResult struct {
	// Package holds metadata about the imported source package.
	Package *PackageImportMetadata `json:"package,omitempty"`
	// Workflows summarizes imported workflows.
	Workflows []PackageImportWorkflowEntry `json:"workflows,omitempty"`
	// Agents summarizes imported agents.
	Agents []PackageImportAgentEntry `json:"agents,omitempty"`
	// Projects summarizes imported projects.
	Projects []PackageImportProjectEntry `json:"projects,omitempty"`
	// Folders summarizes imported folders.
	Folders []PackageImportFolderEntry `json:"folders,omitempty"`
	// Skills summarizes imported skills.
	Skills []PackageImportSkillEntry `json:"skills,omitempty"`
	// Preferences summarizes imported AI preferences.
	Preferences []PackageImportPreferenceEntry `json:"preferences,omitempty"`
	// Credentials summarizes credential resolution outcomes.
	Credentials *PackageImportCredentialsSummary `json:"credentials,omitempty"`
	// DataTables summarizes data table import outcomes.
	DataTables *PackageImportDataTablesSummary `json:"dataTables,omitempty"`
	// Tags summarizes tag import outcomes.
	Tags *PackageImportTagsSummary `json:"tags,omitempty"`
	// Variables summarizes variable import outcomes.
	Variables *PackageImportVariablesSummary `json:"variables,omitempty"`
	// Bindings maps source IDs to local IDs.
	Bindings *PackageImportBindings `json:"bindings,omitempty"`
	// Counts summarizes entity import counts.
	Counts *PackageImportCounts `json:"counts,omitempty"`
	// RemovedFolders lists folders removed during overwrite.
	RemovedFolders []PackageImportRemovedFolder `json:"removedFolders,omitempty"`
	// RemovedWorkflows lists workflows archived or deleted during overwrite.
	RemovedWorkflows []PackageImportRemovedWorkflow `json:"removedWorkflows,omitempty"`
}
```

PackageImportResult is returned by [PackagesService.Import] and
[PackagesService.ImportSelection].

**Campos:**

- `Package` (`*PackageImportMetadata`) — tag ``json:"package,omitempty"``: Package holds metadata about the imported source package.
- `Workflows` (`[]PackageImportWorkflowEntry`) — tag ``json:"workflows,omitempty"``: Workflows summarizes imported workflows.
- `Agents` (`[]PackageImportAgentEntry`) — tag ``json:"agents,omitempty"``: Agents summarizes imported agents.
- `Projects` (`[]PackageImportProjectEntry`) — tag ``json:"projects,omitempty"``: Projects summarizes imported projects.
- `Folders` (`[]PackageImportFolderEntry`) — tag ``json:"folders,omitempty"``: Folders summarizes imported folders.
- `Skills` (`[]PackageImportSkillEntry`) — tag ``json:"skills,omitempty"``: Skills summarizes imported skills.
- `Preferences` (`[]PackageImportPreferenceEntry`) — tag ``json:"preferences,omitempty"``: Preferences summarizes imported AI preferences.
- `Credentials` (`*PackageImportCredentialsSummary`) — tag ``json:"credentials,omitempty"``: Credentials summarizes credential resolution outcomes.
- `DataTables` (`*PackageImportDataTablesSummary`) — tag ``json:"dataTables,omitempty"``: DataTables summarizes data table import outcomes.
- `Tags` (`*PackageImportTagsSummary`) — tag ``json:"tags,omitempty"``: Tags summarizes tag import outcomes.
- `Variables` (`*PackageImportVariablesSummary`) — tag ``json:"variables,omitempty"``: Variables summarizes variable import outcomes.
- `Bindings` (`*PackageImportBindings`) — tag ``json:"bindings,omitempty"``: Bindings maps source IDs to local IDs.
- `Counts` (`*PackageImportCounts`) — tag ``json:"counts,omitempty"``: Counts summarizes entity import counts.
- `RemovedFolders` (`[]PackageImportRemovedFolder`) — tag ``json:"removedFolders,omitempty"``: RemovedFolders lists folders removed during overwrite.
- `RemovedWorkflows` (`[]PackageImportRemovedWorkflow`) — tag ``json:"removedWorkflows,omitempty"``: RemovedWorkflows lists workflows archived or deleted during overwrite.

#### `type PackageImportSelectionRequest` (struct)

```go
type PackageImportSelectionRequest struct {
	// Package streams the gzip package archive bytes.
	Package io.Reader
	// FileName is the filename sent in multipart Content-Disposition (default "package.tar.gz").
	FileName string
	// ContentType is the MIME type for the package part (default "application/gzip").
	ContentType string
	// IdleTimeout sets the per-read inactivity timeout during upload (defaults to 30s).
	IdleTimeout time.Duration
	// ConflictPolicy controls workflow conflict resolution ("new-version", "fail", "skip").
	ConflictPolicy string
	// DeletedPreferenceIDs is a JSON array of preference IDs to remove.
	DeletedPreferenceIDs string
	// DeletedSkillIDs is a JSON array of skill IDs to remove.
	DeletedSkillIDs string
	// DeletedWorkflowIDs is a JSON array of workflow IDs to remove.
	DeletedWorkflowIDs string
	// IDPolicy controls ID assignment ("source").
	IDPolicy string
	// OverwriteDeletionPolicy controls deletions ("archive", "hard-delete").
	OverwriteDeletionPolicy string
	// PreferenceConflictPolicy controls preference conflicts ("fail", "skip", "replace").
	PreferenceConflictPolicy string
	// SelectedPreferenceIDs is a JSON array of preference IDs to import.
	SelectedPreferenceIDs string
	// SelectedProjectID is the target project ID for the selection.
	SelectedProjectID string
	// SelectedSkillIDs is a JSON array of skill IDs to import.
	SelectedSkillIDs string
	// SelectedWorkflowIDs is a JSON array of workflow IDs to import.
	SelectedWorkflowIDs string
}
```

PackageImportSelectionRequest holds parameters for
[PackagesService.ImportSelection]. Callers remain responsible for closing
Package if it implements [io.Closer]; after cancellation, Package must not
be reused.

**Campos:**

- `Package` (`io.Reader`): Package streams the gzip package archive bytes.
- `FileName` (`string`): FileName is the filename sent in multipart Content-Disposition (default "package.tar.gz").
- `ContentType` (`string`): ContentType is the MIME type for the package part (default "application/gzip").
- `IdleTimeout` (`time.Duration`): IdleTimeout sets the per-read inactivity timeout during upload (defaults to 30s).
- `ConflictPolicy` (`string`): ConflictPolicy controls workflow conflict resolution ("new-version", "fail", "skip").
- `DeletedPreferenceIDs` (`string`): DeletedPreferenceIDs is a JSON array of preference IDs to remove.
- `DeletedSkillIDs` (`string`): DeletedSkillIDs is a JSON array of skill IDs to remove.
- `DeletedWorkflowIDs` (`string`): DeletedWorkflowIDs is a JSON array of workflow IDs to remove.
- `IDPolicy` (`string`): IDPolicy controls ID assignment ("source").
- `OverwriteDeletionPolicy` (`string`): OverwriteDeletionPolicy controls deletions ("archive", "hard-delete").
- `PreferenceConflictPolicy` (`string`): PreferenceConflictPolicy controls preference conflicts ("fail", "skip", "replace").
- `SelectedPreferenceIDs` (`string`): SelectedPreferenceIDs is a JSON array of preference IDs to import.
- `SelectedProjectID` (`string`): SelectedProjectID is the target project ID for the selection.
- `SelectedSkillIDs` (`string`): SelectedSkillIDs is a JSON array of skill IDs to import.
- `SelectedWorkflowIDs` (`string`): SelectedWorkflowIDs is a JSON array of workflow IDs to import.

#### `type PackageImportSkillEntry` (struct)

```go
type PackageImportSkillEntry struct {
	// SourceSkillID is the skill ID in the source package.
	SourceSkillID string `json:"sourceSkillId"`
	// LocalID is the skill ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the skill display name.
	Name string `json:"name"`
	// ProjectID is the owning project identifier, if any.
	ProjectID string `json:"projectId,omitempty"`
	// FollowingAgentCount is the number of agents following this skill.
	FollowingAgentCount int `json:"followingAgentCount,omitempty"`
	// Status is "created", "updated", "unchanged", "skipped", or "deleted".
	Status string `json:"status"`
	// Snapshots summarizes imported skill version snapshots.
	Snapshots *SkillSnapshotImportSummary `json:"snapshots,omitempty"`
}
```

PackageImportSkillEntry summarizes one skill imported from a package.

**Campos:**

- `SourceSkillID` (`string`) — tag ``json:"sourceSkillId"``: SourceSkillID is the skill ID in the source package.
- `LocalID` (`string`) — tag ``json:"localId"``: LocalID is the skill ID on the target instance.
- `Name` (`string`) — tag ``json:"name"``: Name is the skill display name.
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID is the owning project identifier, if any.
- `FollowingAgentCount` (`int`) — tag ``json:"followingAgentCount,omitempty"``: FollowingAgentCount is the number of agents following this skill.
- `Status` (`string`) — tag ``json:"status"``: Status is "created", "updated", "unchanged", "skipped", or "deleted".
- `Snapshots` (`*SkillSnapshotImportSummary`) — tag ``json:"snapshots,omitempty"``: Snapshots summarizes imported skill version snapshots.

#### `type PackageImportSkillRef` (struct)

```go
type PackageImportSkillRef struct {
	// ID is the skill identifier.
	ID string `json:"id"`
	// Type is the skill reference type.
	Type string `json:"type"`
	// VersionID is the skill snapshot version identifier.
	VersionID string `json:"versionId,omitempty"`
}
```

PackageImportSkillRef references a skill used by an imported agent.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the skill identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is the skill reference type.
- `VersionID` (`string`) — tag ``json:"versionId,omitempty"``: VersionID is the skill snapshot version identifier.

#### `type PackageImportTagsSummary` (struct)

```go
type PackageImportTagsSummary struct {
	// Created lists newly created tags.
	Created []string `json:"created,omitempty"`
	// Matched lists matched tags.
	Matched []string `json:"matched,omitempty"`
	// Reconciled lists reconciled tags.
	Reconciled []string `json:"reconciled,omitempty"`
	// Renamed lists renamed tags.
	Renamed []string `json:"renamed,omitempty"`
	// Skipped lists skipped tags.
	Skipped []string `json:"skipped,omitempty"`
}
```

PackageImportTagsSummary summarizes tag resolution outcomes.

**Campos:**

- `Created` (`[]string`) — tag ``json:"created,omitempty"``: Created lists newly created tags.
- `Matched` (`[]string`) — tag ``json:"matched,omitempty"``: Matched lists matched tags.
- `Reconciled` (`[]string`) — tag ``json:"reconciled,omitempty"``: Reconciled lists reconciled tags.
- `Renamed` (`[]string`) — tag ``json:"renamed,omitempty"``: Renamed lists renamed tags.
- `Skipped` (`[]string`) — tag ``json:"skipped,omitempty"``: Skipped lists skipped tags.

#### `type PackageImportVariablesSummary` (struct)

```go
type PackageImportVariablesSummary struct {
	// Created lists newly created variables.
	Created []string `json:"created,omitempty"`
	// Matched lists matched variables.
	Matched []string `json:"matched,omitempty"`
	// Missing lists missing variables.
	Missing []string `json:"missing,omitempty"`
	// Stubbed lists stubbed variables.
	Stubbed []string `json:"stubbed,omitempty"`
	// Updated lists updated variables.
	Updated []string `json:"updated,omitempty"`
}
```

PackageImportVariablesSummary summarizes variable resolution outcomes.

**Campos:**

- `Created` (`[]string`) — tag ``json:"created,omitempty"``: Created lists newly created variables.
- `Matched` (`[]string`) — tag ``json:"matched,omitempty"``: Matched lists matched variables.
- `Missing` (`[]string`) — tag ``json:"missing,omitempty"``: Missing lists missing variables.
- `Stubbed` (`[]string`) — tag ``json:"stubbed,omitempty"``: Stubbed lists stubbed variables.
- `Updated` (`[]string`) — tag ``json:"updated,omitempty"``: Updated lists updated variables.

#### `type PackageImportWorkflowEntry` (struct)

```go
type PackageImportWorkflowEntry struct {
	// SourceWorkflowID is the workflow ID in the source package.
	SourceWorkflowID string `json:"sourceWorkflowId"`
	// LocalID is the workflow ID on the target instance.
	LocalID string `json:"localId"`
	// Name is the workflow display name.
	Name string `json:"name"`
	// ProjectID is the destination project identifier.
	ProjectID string `json:"projectId"`
	// ParentFolderID is the destination parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// ActiveVersionID is the active version identifier after import, if any.
	ActiveVersionID string `json:"activeVersionId,omitempty"`
	// IsArchived reports whether the workflow is archived.
	IsArchived bool `json:"isArchived,omitempty"`
	// Status is the import outcome ("created", "updated", "skipped").
	Status string `json:"status"`
	// Publishing holds the post-import publishing status.
	Publishing *PackageImportPublishingStatus `json:"publishing,omitempty"`
}
```

PackageImportWorkflowEntry summarizes one workflow imported from a package.

**Campos:**

- `SourceWorkflowID` (`string`) — tag ``json:"sourceWorkflowId"``: SourceWorkflowID is the workflow ID in the source package.
- `LocalID` (`string`) — tag ``json:"localId"``: LocalID is the workflow ID on the target instance.
- `Name` (`string`) — tag ``json:"name"``: Name is the workflow display name.
- `ProjectID` (`string`) — tag ``json:"projectId"``: ProjectID is the destination project identifier.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the destination parent folder identifier, if any.
- `ActiveVersionID` (`string`) — tag ``json:"activeVersionId,omitempty"``: ActiveVersionID is the active version identifier after import, if any.
- `IsArchived` (`bool`) — tag ``json:"isArchived,omitempty"``: IsArchived reports whether the workflow is archived.
- `Status` (`string`) — tag ``json:"status"``: Status is the import outcome ("created", "updated", "skipped").
- `Publishing` (`*PackageImportPublishingStatus`) — tag ``json:"publishing,omitempty"``: Publishing holds the post-import publishing status.

#### `type PackagesService` (struct)

```go
type PackagesService struct {
	// client is the owning SDK client.
	client *Client
}
```

PackagesService provides n8n package export and import operations
(/n8n-packages/export, /n8n-packages/import, /n8n-packages/import-selection).

**Métodos:**

```go
func (s *PackagesService) Export(ctx context.Context, in PackageExportRequest, opts PackageExportOptions) ([]byte, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PackageExportRequest`, `opts PackageExportOptions`
- **Retornos:** `[]byte`, `*Response`, `error`

Export exports selected workflows, agents, folders, projects, skills, and
preferences as a gzip package archive. It uses a per-read inactivity timeout
and enforces opts.MaxBytes (defaulting to the client's maxResponseBytes).

```go
func (s *PackagesService) Import(ctx context.Context, in PackageImportRequest, opts ...CallOption) (*PackageImportResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PackageImportRequest`, `opts ...CallOption`
- **Retornos:** `*PackageImportResult`, `*Response`, `error`

Import imports a gzip n8n package archive via multipart/form-data streaming.
Because importing may create, modify, publish, or delete workflows, it is
never retried automatically.

```go
func (s *PackagesService) ImportSelection(ctx context.Context, in PackageImportSelectionRequest, opts ...CallOption) (*PackageImportResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PackageImportSelectionRequest`, `opts ...CallOption`
- **Retornos:** `*PackageImportResult`, `*Response`, `error`

ImportSelection imports a selected subset of resources from a gzip n8n
package archive via multipart/form-data streaming. Because importing may
modify or delete workflows, it is never retried automatically.

#### `type Page` (struct)

```go
type Page[T any] struct {
	// Data contains the resources returned in this page.
	Data []T `json:"data"`
	// NextCursor is the opaque cursor to request the next page, or empty when no
	// further pages exist.
	NextCursor string `json:"nextCursor,omitempty"`
}
```

Page holds a single page of items returned by a cursor-paginated n8n Public
API list endpoint.

**Campos:**

- `Data` (`[]T`) — tag ``json:"data"``: Data contains the resources returned in this page.
- `NextCursor` (`string`) — tag ``json:"nextCursor,omitempty"``: NextCursor is the opaque cursor to request the next page, or empty when no

#### `type PoliciesService` (struct)

```go
type PoliciesService struct {
	// client is the owning SDK client.
	client *Client
}
```

PoliciesService provides operations on node type and credential type
governance policies. Requires a paid n8n Enterprise license.

**Métodos:**

```go
func (s *PoliciesService) CreateCredentialTypePolicyDocument(ctx context.Context, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PolicyDocument`, `opts ...CallOption`
- **Retornos:** `*PolicyDocumentWriteResult`, `*Response`, `error`

CreateCredentialTypePolicyDocument creates a new credential type policy document (Enterprise).

```go
func (s *PoliciesService) CreateNodeTypePolicyDocument(ctx context.Context, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PolicyDocument`, `opts ...CallOption`
- **Retornos:** `*PolicyDocumentWriteResult`, `*Response`, `error`

CreateNodeTypePolicyDocument creates a new node type policy document (Enterprise).

```go
func (s *PoliciesService) DeleteCredentialTypePolicyDocument(ctx context.Context, policyID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

DeleteCredentialTypePolicyDocument permanently deletes a credential type policy document (Enterprise).
This operation deletes policy data and is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *PoliciesService) DeleteNodeTypePolicyDocument(ctx context.Context, policyID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

DeleteNodeTypePolicyDocument permanently deletes a node type policy document (Enterprise).
This operation deletes policy data and is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *PoliciesService) GetCredentialTypeInstancePolicy(ctx context.Context) (*PolicyEffective, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*PolicyEffective`, `*Response`, `error`

GetCredentialTypeInstancePolicy retrieves the instance-level credential type policy (Enterprise).

```go
func (s *PoliciesService) GetCredentialTypePolicyAttachments(ctx context.Context, scopeID string) (*PolicyAttachments, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `scopeID string`
- **Retornos:** `*PolicyAttachments`, `*Response`, `error`

GetCredentialTypePolicyAttachments retrieves credential type policy attachments for a scope (Enterprise).

```go
func (s *PoliciesService) GetCredentialTypePolicyDocument(ctx context.Context, policyID string) (*PolicyDocument, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`
- **Retornos:** `*PolicyDocument`, `*Response`, `error`

GetCredentialTypePolicyDocument retrieves a credential type policy document by ID (Enterprise).

```go
func (s *PoliciesService) GetCredentialTypeProjectPolicy(ctx context.Context, projectID string) (*PolicyEffective, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`
- **Retornos:** `*PolicyEffective`, `*Response`, `error`

GetCredentialTypeProjectPolicy retrieves the effective credential type policy for a project (Enterprise).

```go
func (s *PoliciesService) GetNodeTypeInstancePolicy(ctx context.Context) (*PolicyEffective, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*PolicyEffective`, `*Response`, `error`

GetNodeTypeInstancePolicy retrieves the instance-level node type policy (Enterprise).

```go
func (s *PoliciesService) GetNodeTypePolicyAttachments(ctx context.Context, scopeID string) (*PolicyAttachments, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `scopeID string`
- **Retornos:** `*PolicyAttachments`, `*Response`, `error`

GetNodeTypePolicyAttachments retrieves node type policy attachments for a scope (Enterprise).

```go
func (s *PoliciesService) GetNodeTypePolicyDocument(ctx context.Context, policyID string) (*PolicyDocument, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`
- **Retornos:** `*PolicyDocument`, `*Response`, `error`

GetNodeTypePolicyDocument retrieves a node type policy document by ID (Enterprise).

```go
func (s *PoliciesService) GetNodeTypeProjectPolicy(ctx context.Context, projectID string) (*PolicyEffective, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`
- **Retornos:** `*PolicyEffective`, `*Response`, `error`

GetNodeTypeProjectPolicy retrieves the effective node type policy for a project (Enterprise).

```go
func (s *PoliciesService) ListCredentialTypePolicyDocuments(ctx context.Context, opts ListOptions) (Page[PolicyDocument], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[PolicyDocument]`, `*Response`, `error`

ListCredentialTypePolicyDocuments returns a page of credential type policy documents (Enterprise).

```go
func (s *PoliciesService) ListNodeTypePolicyDocuments(ctx context.Context, opts ListOptions) (Page[PolicyDocument], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[PolicyDocument]`, `*Response`, `error`

ListNodeTypePolicyDocuments returns a page of node type policy documents (Enterprise).

```go
func (s *PoliciesService) PutCredentialTypeInstancePolicy(ctx context.Context, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PolicyEffective`, `opts ...CallOption`
- **Retornos:** `*PolicyEffective`, `*Response`, `error`

PutCredentialTypeInstancePolicy updates the instance-level credential type policy (Enterprise).

```go
func (s *PoliciesService) PutCredentialTypeProjectPolicy(ctx context.Context, projectID string, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `in PolicyEffective`, `opts ...CallOption`
- **Retornos:** `*PolicyEffective`, `*Response`, `error`

PutCredentialTypeProjectPolicy updates the credential type policy for a project (Enterprise).

```go
func (s *PoliciesService) PutNodeTypeInstancePolicy(ctx context.Context, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PolicyEffective`, `opts ...CallOption`
- **Retornos:** `*PolicyEffective`, `*Response`, `error`

PutNodeTypeInstancePolicy updates the instance-level node type policy (Enterprise).

```go
func (s *PoliciesService) PutNodeTypeProjectPolicy(ctx context.Context, projectID string, in PolicyEffective, opts ...CallOption) (*PolicyEffective, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `in PolicyEffective`, `opts ...CallOption`
- **Retornos:** `*PolicyEffective`, `*Response`, `error`

PutNodeTypeProjectPolicy updates the node type policy for a project (Enterprise).

```go
func (s *PoliciesService) ReplaceCredentialTypePolicyAttachments(ctx context.Context, scopeID string, in PolicyAttachments, opts ...CallOption) (*PolicyAttachments, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `scopeID string`, `in PolicyAttachments`, `opts ...CallOption`
- **Retornos:** `*PolicyAttachments`, `*Response`, `error`

ReplaceCredentialTypePolicyAttachments replaces credential type policy attachments for a scope (Enterprise).

```go
func (s *PoliciesService) ReplaceNodeTypePolicyAttachments(ctx context.Context, scopeID string, in PolicyAttachments, opts ...CallOption) (*PolicyAttachments, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `scopeID string`, `in PolicyAttachments`, `opts ...CallOption`
- **Retornos:** `*PolicyAttachments`, `*Response`, `error`

ReplaceNodeTypePolicyAttachments replaces node type policy attachments for a scope (Enterprise).

```go
func (s *PoliciesService) UpdateCredentialTypePolicyDocument(ctx context.Context, policyID string, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `in PolicyDocument`, `opts ...CallOption`
- **Retornos:** `*PolicyDocumentWriteResult`, `*Response`, `error`

UpdateCredentialTypePolicyDocument updates a credential type policy document by ID (Enterprise).

```go
func (s *PoliciesService) UpdateNodeTypePolicyDocument(ctx context.Context, policyID string, in PolicyDocument, opts ...CallOption) (*PolicyDocumentWriteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `policyID string`, `in PolicyDocument`, `opts ...CallOption`
- **Retornos:** `*PolicyDocumentWriteResult`, `*Response`, `error`

UpdateNodeTypePolicyDocument updates a node type policy document by ID (Enterprise).

#### `type PolicyAttachment` (struct)

```go
type PolicyAttachment struct {
	// PolicyID is the attached policy document identifier.
	PolicyID string `json:"policyId"`
	// Priority controls evaluation precedence.
	Priority int `json:"priority"`
	// IsFloor marks the attachment as a non-overridable floor policy.
	IsFloor bool `json:"isFloor"`
	// Rules holds the resolved rules of the attached policy when returned.
	Rules []PolicyRule `json:"rules,omitempty"`
}
```

PolicyAttachment binds a policy document to a scope with a priority.

**Campos:**

- `PolicyID` (`string`) — tag ``json:"policyId"``: PolicyID is the attached policy document identifier.
- `Priority` (`int`) — tag ``json:"priority"``: Priority controls evaluation precedence.
- `IsFloor` (`bool`) — tag ``json:"isFloor"``: IsFloor marks the attachment as a non-overridable floor policy.
- `Rules` (`[]PolicyRule`) — tag ``json:"rules,omitempty"``: Rules holds the resolved rules of the attached policy when returned.

#### `type PolicyAttachments` (struct)

```go
type PolicyAttachments struct {
	// Attachments lists the attached policies in priority order.
	Attachments []PolicyAttachment `json:"attachments"`
	// Version is the optimistic concurrency version number.
	Version int `json:"version"`
}
```

PolicyAttachments represents the set of policy attachments on a scope.

**Campos:**

- `Attachments` (`[]PolicyAttachment`) — tag ``json:"attachments"``: Attachments lists the attached policies in priority order.
- `Version` (`int`) — tag ``json:"version"``: Version is the optimistic concurrency version number.

#### `type PolicyDocument` (struct)

```go
type PolicyDocument struct {
	// ID is the unique policy document identifier.
	ID string `json:"id,omitempty"`
	// Kind identifies the policy document kind.
	Kind string `json:"kind,omitempty"`
	// Rules lists the ordered policy rules.
	Rules []PolicyRule `json:"rules"`
	// Version is the optimistic concurrency version number.
	Version int `json:"version,omitempty"`
	// UpdatedBy is the identifier of the user who last updated the document.
	UpdatedBy string `json:"updatedBy,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PolicyDocument represents a reusable node-type or credential-type policy
document.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique policy document identifier.
- `Kind` (`string`) — tag ``json:"kind,omitempty"``: Kind identifies the policy document kind.
- `Rules` (`[]PolicyRule`) — tag ``json:"rules"``: Rules lists the ordered policy rules.
- `Version` (`int`) — tag ``json:"version,omitempty"``: Version is the optimistic concurrency version number.
- `UpdatedBy` (`string`) — tag ``json:"updatedBy,omitempty"``: UpdatedBy is the identifier of the user who last updated the document.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PolicyDocument) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [PolicyDocument] including any unknown fields preserved in Extra.

```go
func (p *PolicyDocument) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [PolicyDocument] and preserves unknown fields in Extra.

#### `type PolicyDocumentWriteResult` (struct)

```go
type PolicyDocumentWriteResult struct {
	// Policy is the created or updated policy document.
	Policy PolicyDocument `json:"policy"`
	// Warnings lists any non-fatal rule warnings.
	Warnings []PolicyWarning `json:"warnings,omitempty"`
}
```

PolicyDocumentWriteResult is returned when creating or updating a policy
document.

**Campos:**

- `Policy` (`PolicyDocument`) — tag ``json:"policy"``: Policy is the created or updated policy document.
- `Warnings` (`[]PolicyWarning`) — tag ``json:"warnings,omitempty"``: Warnings lists any non-fatal rule warnings.

#### `type PolicyEffective` (struct)

```go
type PolicyEffective struct {
	// DefaultAction is "allow", "deny", or "delegate".
	DefaultAction string `json:"defaultAction"`
	// Rules lists the ordered policy rules.
	Rules []PolicyRule `json:"rules"`
	// ScopeID is the scope identifier, when returned.
	ScopeID string `json:"scopeId,omitempty"`
	// Version is the optimistic concurrency version number.
	Version int `json:"version"`
	// Warnings lists any non-fatal warnings detected on the policy.
	Warnings []PolicyWarning `json:"warnings,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PolicyEffective represents the effective governance policy for the instance
or a project.

**Campos:**

- `DefaultAction` (`string`) — tag ``json:"defaultAction"``: DefaultAction is "allow", "deny", or "delegate".
- `Rules` (`[]PolicyRule`) — tag ``json:"rules"``: Rules lists the ordered policy rules.
- `ScopeID` (`string`) — tag ``json:"scopeId,omitempty"``: ScopeID is the scope identifier, when returned.
- `Version` (`int`) — tag ``json:"version"``: Version is the optimistic concurrency version number.
- `Warnings` (`[]PolicyWarning`) — tag ``json:"warnings,omitempty"``: Warnings lists any non-fatal warnings detected on the policy.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PolicyEffective) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [PolicyEffective] including any unknown fields preserved in Extra.

```go
func (p *PolicyEffective) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [PolicyEffective] and preserves unknown fields in Extra.

#### `type PolicyRule` (struct)

```go
type PolicyRule struct {
	// ID is the unique rule identifier.
	ID string `json:"id"`
	// Action is "allow", "deny", or "delegate".
	Action string `json:"action"`
	// Selector identifies which node or credential types this rule matches.
	Selector PolicySelector `json:"selector"`
}
```

PolicyRule defines one allow, deny, or delegate rule inside a governance
policy.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique rule identifier.
- `Action` (`string`) — tag ``json:"action"``: Action is "allow", "deny", or "delegate".
- `Selector` (`PolicySelector`) — tag ``json:"selector"``: Selector identifies which node or credential types this rule matches.

#### `type PolicySelector` (struct)

```go
type PolicySelector struct {
	// Kind is the selector kind ("name", "package", or "extends").
	Kind string `json:"kind"`
	// Value is the node type, package name, or extended credential type.
	Value string `json:"value"`
}
```

PolicySelector matches a node type or credential type by name, package, or
base credential extension.

**Campos:**

- `Kind` (`string`) — tag ``json:"kind"``: Kind is the selector kind ("name", "package", or "extends").
- `Value` (`string`) — tag ``json:"value"``: Value is the node type, package name, or extended credential type.

#### `type PolicyWarning` (struct)

```go
type PolicyWarning struct {
	// Kind is "shadowed", "notLoaded", or "blockedByInstance".
	Kind string `json:"kind"`
	// RuleID is the identifier of the affected rule.
	RuleID string `json:"ruleId"`
	// ShadowedByRuleID is set when Kind is "shadowed".
	ShadowedByRuleID string `json:"shadowedByRuleId,omitempty"`
}
```

PolicyWarning represents a validation warning returned when saving or
evaluating a governance policy ("shadowed", "notLoaded", or
"blockedByInstance").

**Campos:**

- `Kind` (`string`) — tag ``json:"kind"``: Kind is "shadowed", "notLoaded", or "blockedByInstance".
- `RuleID` (`string`) — tag ``json:"ruleId"``: RuleID is the identifier of the affected rule.
- `ShadowedByRuleID` (`string`) — tag ``json:"shadowedByRuleId,omitempty"``: ShadowedByRuleID is set when Kind is "shadowed".

#### `type Project` (struct)

```go
type Project struct {
	// ID is the unique project identifier.
	ID string `json:"id,omitempty"`
	// Name is the project display name.
	Name string `json:"name"`
	// Type is the project kind ("personal" or "team").
	Type string `json:"type,omitempty"`
	// Description is the optional project description.
	Description string `json:"description,omitempty"`
	// CreatorID is the identifier of the user who created the project.
	CreatorID string `json:"creatorId,omitempty"`
	// Icon holds optional icon metadata for the project.
	Icon *ProjectIconDetail `json:"icon,omitempty"`
	// CustomTelemetryTags holds custom key-value telemetry tags for the project.
	CustomTelemetryTags []TelemetryTag `json:"customTelemetryTags,omitempty"`
	// Role is the caller's role in the project, when returned on creation.
	Role string `json:"role,omitempty"`
	// Scopes lists the caller's permission scopes in the project, when returned.
	Scopes []string `json:"scopes,omitempty"`
	// CreatedAt is the timestamp when the project was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the project was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Project represents an n8n project (personal or team).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique project identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the project display name.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the project kind ("personal" or "team").
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional project description.
- `CreatorID` (`string`) — tag ``json:"creatorId,omitempty"``: CreatorID is the identifier of the user who created the project.
- `Icon` (`*ProjectIconDetail`) — tag ``json:"icon,omitempty"``: Icon holds optional icon metadata for the project.
- `CustomTelemetryTags` (`[]TelemetryTag`) — tag ``json:"customTelemetryTags,omitempty"``: CustomTelemetryTags holds custom key-value telemetry tags for the project.
- `Role` (`string`) — tag ``json:"role,omitempty"``: Role is the caller's role in the project, when returned on creation.
- `Scopes` (`[]string`) — tag ``json:"scopes,omitempty"``: Scopes lists the caller's permission scopes in the project, when returned.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the project was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the project was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields across round-trips.

**Métodos:**

```go
func (p Project) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Project] including any unknown fields in Extra.

```go
func (p *Project) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Project] while preserving unknown fields in Extra.

#### `type ProjectAddUsersRequest` (struct)

```go
type ProjectAddUsersRequest struct {
	// Relations lists the user-role bindings to add to the project.
	Relations []ProjectUserRelation `json:"relations"`
}
```

ProjectAddUsersRequest holds parameters for [ProjectsService.AddUsers].

**Campos:**

- `Relations` (`[]ProjectUserRelation`) — tag ``json:"relations"``: Relations lists the user-role bindings to add to the project.

#### `type ProjectExecutionLimit` (struct)

```go
type ProjectExecutionLimit struct {
	// Source is "none", "project", or "policy".
	Source string `json:"source"`
	// PolicyID is the policy UUID when Source is "policy".
	PolicyID string `json:"policyId,omitempty"`
	// PolicyName is the policy display name when returned with Source "policy".
	PolicyName string `json:"policyName,omitempty"`
	// MaxExecutions is the per-project limit when Source is "project".
	MaxExecutions Nullable[int] `json:"maxExecutions,omitzero"`
	// PeriodUnit is the quota period ("day", "week", "month") when Source is "project".
	PeriodUnit string `json:"periodUnit,omitempty"`
}
```

ProjectExecutionLimit describes or configures the execution limit for a
specific project (v3+, Enterprise). Set Source to "project" (with
MaxExecutions and PeriodUnit) or "policy" (with PolicyID).

**Campos:**

- `Source` (`string`) — tag ``json:"source"``: Source is "none", "project", or "policy".
- `PolicyID` (`string`) — tag ``json:"policyId,omitempty"``: PolicyID is the policy UUID when Source is "policy".
- `PolicyName` (`string`) — tag ``json:"policyName,omitempty"``: PolicyName is the policy display name when returned with Source "policy".
- `MaxExecutions` (`Nullable[int]`) — tag ``json:"maxExecutions,omitzero"``: MaxExecutions is the per-project limit when Source is "project".
- `PeriodUnit` (`string`) — tag ``json:"periodUnit,omitempty"``: PeriodUnit is the quota period ("day", "week", "month") when Source is "project".

#### `type ProjectIcon` (struct)

```go
type ProjectIcon struct {
	// Type is the icon kind (for example, "emoji" or "icon").
	Type string `json:"type,omitempty"`
	// Value is the emoji character or icon name.
	Value string `json:"value,omitempty"`
}
```

ProjectIcon represents the icon or emoji configured for an n8n project.

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the icon kind (for example, "emoji" or "icon").
- `Value` (`string`) — tag ``json:"value,omitempty"``: Value is the emoji character or icon name.

#### `type ProjectIconDetail` (struct)

```go
type ProjectIconDetail struct {
	// Type is the icon kind ("emoji" or "icon").
	Type string `json:"type"`
	// Value is the emoji character or icon name.
	Value string `json:"value"`
	// Color is an optional icon color.
	Color string `json:"color,omitempty"`
}
```

ProjectIconDetail configures an icon or emoji with optional color on a
[Project].

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type is the icon kind ("emoji" or "icon").
- `Value` (`string`) — tag ``json:"value"``: Value is the emoji character or icon name.
- `Color` (`string`) — tag ``json:"color,omitempty"``: Color is an optional icon color.

#### `type ProjectSummary` (struct)

```go
type ProjectSummary struct {
	// ID is the unique project identifier.
	ID string `json:"id"`
	// Name is the project display name.
	Name string `json:"name"`
	// Type is the project kind ("personal" or "team").
	Type string `json:"type"`
	// Description is the optional project description.
	Description string `json:"description,omitempty"`
	// CreatorID is the identifier of the user who created the project.
	CreatorID string `json:"creatorId,omitempty"`
	// Icon is the optional project icon.
	Icon *ProjectIcon `json:"icon,omitempty"`
	// CustomTelemetryTags holds custom telemetry tags attached to the project.
	CustomTelemetryTags json.RawMessage `json:"customTelemetryTags,omitempty"`
	// CreatedAt is the timestamp when the project was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the project was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}
```

ProjectSummary holds project metadata embedded in workflow and credential
sharing records.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique project identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the project display name.
- `Type` (`string`) — tag ``json:"type"``: Type is the project kind ("personal" or "team").
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional project description.
- `CreatorID` (`string`) — tag ``json:"creatorId,omitempty"``: CreatorID is the identifier of the user who created the project.
- `Icon` (`*ProjectIcon`) — tag ``json:"icon,omitempty"``: Icon is the optional project icon.
- `CustomTelemetryTags` (`json.RawMessage`) — tag ``json:"customTelemetryTags,omitempty"``: CustomTelemetryTags holds custom telemetry tags attached to the project.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the project was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the project was last updated.

#### `type ProjectUserRelation` (struct)

```go
type ProjectUserRelation struct {
	// UserID is the target user identifier.
	UserID string `json:"userId"`
	// Role is the project role slug to assign.
	Role string `json:"role"`
}
```

ProjectUserRelation associates a user with a role inside a project.

**Campos:**

- `UserID` (`string`) — tag ``json:"userId"``: UserID is the target user identifier.
- `Role` (`string`) — tag ``json:"role"``: Role is the project role slug to assign.

#### `type ProjectUserRoleRequest` (struct)

```go
type ProjectUserRoleRequest struct {
	// Role is the new project role slug for the user.
	Role string `json:"role"`
}
```

ProjectUserRoleRequest holds parameters for [ProjectsService.ChangeUserRole].

**Campos:**

- `Role` (`string`) — tag ``json:"role"``: Role is the new project role slug for the user.

#### `type ProjectsService` (struct)

```go
type ProjectsService struct {
	// client is the owning SDK client.
	client *Client
}
```

ProjectsService provides operations on n8n projects, project members, and
folders. Multiple team projects require a paid n8n Enterprise license.

**Métodos:**

```go
func (s *ProjectsService) AddUsers(ctx context.Context, projectID string, in ProjectAddUsersRequest, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `in ProjectAddUsersRequest`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

AddUsers adds one or more users to a project.

```go
func (s *ProjectsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Project, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Project, error]`

All returns an iterator over all projects.

```go
func (s *ProjectsService) ChangeUserRole(ctx context.Context, projectID, userID string, in ProjectUserRoleRequest, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `userID string`, `in ProjectUserRoleRequest`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

ChangeUserRole updates a user's role within a project.

```go
func (s *ProjectsService) Create(ctx context.Context, in Project, opts ...CallOption) (*Project, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in Project`, `opts ...CallOption`
- **Retornos:** `*Project`, `*Response`, `error`

Create creates a new project. Requires a paid n8n Enterprise license for
team projects. Read-only fields and Extra on in are omitted.

```go
func (s *ProjectsService) CreateFolder(ctx context.Context, projectID string, in FolderUpsert, opts ...CallOption) (*Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `in FolderUpsert`, `opts ...CallOption`
- **Retornos:** `*Folder`, `*Response`, `error`

CreateFolder creates a folder inside a project.

```go
func (s *ProjectsService) Delete(ctx context.Context, projectID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a project. This operation deletes data and is
never retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *ProjectsService) DeleteFolder(ctx context.Context, projectID, folderID, transferToFolderID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `folderID string`, `transferToFolderID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

DeleteFolder permanently deletes a folder, optionally transferring contents
to transferToFolderID. This operation deletes data and is never retried
automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *ProjectsService) GetFolder(ctx context.Context, projectID, folderID string) (*Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `folderID string`
- **Retornos:** `*Folder`, `*Response`, `error`

GetFolder retrieves a folder by ID.

```go
func (s *ProjectsService) List(ctx context.Context, opts ListOptions) (Page[Project], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Project]`, `*Response`, `error`

List returns a single page of projects.

```go
func (s *ProjectsService) ListFolders(ctx context.Context, projectID string, opts FolderListOptions) (*FolderList, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `opts FolderListOptions`
- **Retornos:** `*FolderList`, `*Response`, `error`

ListFolders returns folders inside a project matching opts.

```go
func (s *ProjectsService) ListUsers(ctx context.Context, projectID string, opts ListOptions) (Page[User], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `opts ListOptions`
- **Retornos:** `Page[User]`, `*Response`, `error`

ListUsers returns a single page of users belonging to a project.

```go
func (s *ProjectsService) RemoveUser(ctx context.Context, projectID, userID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `userID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

RemoveUser removes a user from a project. This operation removes access and
is never retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *ProjectsService) Update(ctx context.Context, projectID string, in Project, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `in Project`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Update updates a project's metadata. Read-only fields and Extra on in are
omitted.

```go
func (s *ProjectsService) UpdateFolder(ctx context.Context, projectID, folderID string, in FolderUpsert, opts ...CallOption) (*Folder, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `folderID string`, `in FolderUpsert`, `opts ...CallOption`
- **Retornos:** `*Folder`, `*Response`, `error`

UpdateFolder updates a folder's name or parent folder.

#### `type PromotionAccessRequirement` (struct)

```go
type PromotionAccessRequirement struct {
	// Code is "access-required".
	Code string `json:"code"`
	// Kind is "credential".
	Kind string `json:"kind"`
	// SourceID is the source credential identifier.
	SourceID string `json:"sourceId"`
	// Name is the credential name.
	Name string `json:"name"`
	// CredentialType is the credential type name.
	CredentialType string `json:"credentialType"`
	// Consumers lists consuming projects and workflows.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}
```

PromotionAccessRequirement describes a credential that requires access before
apply.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is "access-required".
- `Kind` (`string`) — tag ``json:"kind"``: Kind is "credential".
- `SourceID` (`string`) — tag ``json:"sourceId"``: SourceID is the source credential identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the credential name.
- `CredentialType` (`string`) — tag ``json:"credentialType"``: CredentialType is the credential type name.
- `Consumers` (`[]PromotionConsumer`) — tag ``json:"consumers,omitempty"``: Consumers lists consuming projects and workflows.

#### `type PromotionApplyCheck` (struct)

```go
type PromotionApplyCheck struct {
	// AccessRequirements lists credentials requiring access.
	AccessRequirements []PromotionAccessRequirement `json:"accessRequirements,omitempty"`
	// Conflicts holds blocking conflict entries.
	Conflicts []PromotionApplyConflict `json:"conflicts,omitempty"`
	// MissingBindings holds missing credential or variable bindings.
	MissingBindings []PromotionMissingBinding `json:"missingBindings,omitempty"`
	// MissingDependencies lists missing dependencies.
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies,omitempty"`
	// MissingProjects lists projects missing from the target instance.
	MissingProjects []PromotionMissingProject `json:"missingProjects,omitempty"`
	// Warnings lists non-blocking apply warnings.
	Warnings []PromotionApplyWarning `json:"warnings,omitempty"`
	// MovedFolders lists folders that moved across projects, when reported.
	MovedFolders []PromotionMovedResource `json:"movedFolders,omitempty"`
	// MovedWorkflows lists workflows that moved across projects, when reported.
	MovedWorkflows []PromotionMovedResource `json:"movedWorkflows,omitempty"`
}
```

PromotionApplyCheck holds pre-apply conflict, binding, and warning checks.

**Campos:**

- `AccessRequirements` (`[]PromotionAccessRequirement`) — tag ``json:"accessRequirements,omitempty"``: AccessRequirements lists credentials requiring access.
- `Conflicts` (`[]PromotionApplyConflict`) — tag ``json:"conflicts,omitempty"``: Conflicts holds blocking conflict entries.
- `MissingBindings` (`[]PromotionMissingBinding`) — tag ``json:"missingBindings,omitempty"``: MissingBindings holds missing credential or variable bindings.
- `MissingDependencies` (`[]PromotionMissingDependency`) — tag ``json:"missingDependencies,omitempty"``: MissingDependencies lists missing dependencies.
- `MissingProjects` (`[]PromotionMissingProject`) — tag ``json:"missingProjects,omitempty"``: MissingProjects lists projects missing from the target instance.
- `Warnings` (`[]PromotionApplyWarning`) — tag ``json:"warnings,omitempty"``: Warnings lists non-blocking apply warnings.
- `MovedFolders` (`[]PromotionMovedResource`) — tag ``json:"movedFolders,omitempty"``: MovedFolders lists folders that moved across projects, when reported.
- `MovedWorkflows` (`[]PromotionMovedResource`) — tag ``json:"movedWorkflows,omitempty"``: MovedWorkflows lists workflows that moved across projects, when reported.

#### `type PromotionApplyConflict` (struct)

```go
type PromotionApplyConflict struct {
	// Kind is "credential", "variable", "project", "data-table", "workflow",
	// "folder", or "tag".
	Kind string `json:"kind"`
	// Code is the conflict code (for example, "missing-id", "type-mismatch").
	Code string `json:"code"`
	// ID is the resource identifier when applicable.
	ID string `json:"id,omitempty"`
	// SourceID is the source credential identifier when applicable.
	SourceID string `json:"sourceId,omitempty"`
	// Name is the resource display name.
	Name string `json:"name,omitempty"`
	// Reason explains the conflict cause.
	Reason string `json:"reason,omitempty"`
	// FilePath is the repository file path when applicable.
	FilePath string `json:"filePath,omitempty"`
	// ReferenceFiles lists files referencing the conflicting resource.
	ReferenceFiles []string `json:"referenceFiles,omitempty"`
	// ExpectedTypes lists expected credential types.
	ExpectedTypes []string `json:"expectedTypes,omitempty"`
	// TargetType is the conflicting target credential type.
	TargetType string `json:"targetType,omitempty"`
	// UsageScope is the credential usage scope when incompatible.
	UsageScope string `json:"usageScope,omitempty"`
	// Project identifies the affected project when applicable.
	Project *PromotionNamedRef `json:"project,omitempty"`
	// InstanceProject identifies the current local project on moved conflicts.
	InstanceProject *PromotionNamedRef `json:"instanceProject,omitempty"`
	// ProjectExists reports whether the target project exists on moved conflicts.
	ProjectExists bool `json:"projectExists,omitempty"`
	// Workflows lists affected workflows on project conflicts.
	Workflows []PromotionNamedRef `json:"workflows,omitempty"`
	// Changes lists destructive data table schema changes.
	Changes []PromotionDataTableChange `json:"changes,omitempty"`
	// Consumers lists projects and workflows referencing the resource.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}
```

PromotionApplyConflict represents a conflict blocking a promotion apply.
Kind and Code identify the specific conflict variant.

**Campos:**

- `Kind` (`string`) — tag ``json:"kind"``: Kind is "credential", "variable", "project", "data-table", "workflow",
- `Code` (`string`) — tag ``json:"code"``: Code is the conflict code (for example, "missing-id", "type-mismatch").
- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the resource identifier when applicable.
- `SourceID` (`string`) — tag ``json:"sourceId,omitempty"``: SourceID is the source credential identifier when applicable.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the resource display name.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason explains the conflict cause.
- `FilePath` (`string`) — tag ``json:"filePath,omitempty"``: FilePath is the repository file path when applicable.
- `ReferenceFiles` (`[]string`) — tag ``json:"referenceFiles,omitempty"``: ReferenceFiles lists files referencing the conflicting resource.
- `ExpectedTypes` (`[]string`) — tag ``json:"expectedTypes,omitempty"``: ExpectedTypes lists expected credential types.
- `TargetType` (`string`) — tag ``json:"targetType,omitempty"``: TargetType is the conflicting target credential type.
- `UsageScope` (`string`) — tag ``json:"usageScope,omitempty"``: UsageScope is the credential usage scope when incompatible.
- `Project` (`*PromotionNamedRef`) — tag ``json:"project,omitempty"``: Project identifies the affected project when applicable.
- `InstanceProject` (`*PromotionNamedRef`) — tag ``json:"instanceProject,omitempty"``: InstanceProject identifies the current local project on moved conflicts.
- `ProjectExists` (`bool`) — tag ``json:"projectExists,omitempty"``: ProjectExists reports whether the target project exists on moved conflicts.
- `Workflows` (`[]PromotionNamedRef`) — tag ``json:"workflows,omitempty"``: Workflows lists affected workflows on project conflicts.
- `Changes` (`[]PromotionDataTableChange`) — tag ``json:"changes,omitempty"``: Changes lists destructive data table schema changes.
- `Consumers` (`[]PromotionConsumer`) — tag ``json:"consumers,omitempty"``: Consumers lists projects and workflows referencing the resource.

#### `type PromotionApplyCounts` (struct)

```go
type PromotionApplyCounts struct {
	// Workflows holds workflow apply counts.
	Workflows *PromotionApplyWorkflowCounts `json:"workflows,omitempty"`
	// Credentials holds credential apply counts.
	Credentials *PromotionApplyCredentialCounts `json:"credentials,omitempty"`
	// DataTables holds data table apply counts.
	DataTables *PackageImportDataTablesSummary `json:"dataTables,omitempty"`
	// Folders holds folder apply counts.
	Folders *PromotionApplyFolderCounts `json:"folders,omitempty"`
	// Projects holds project apply counts.
	Projects *PromotionApplyProjectCounts `json:"projects,omitempty"`
	// Tags holds tag apply counts.
	Tags *PromotionApplyTagCounts `json:"tags,omitempty"`
	// Variables holds variable apply counts.
	Variables *PromotionApplyVariableCounts `json:"variables,omitempty"`
}
```

PromotionApplyCounts summarizes all entity counts from a completed apply.

**Campos:**

- `Workflows` (`*PromotionApplyWorkflowCounts`) — tag ``json:"workflows,omitempty"``: Workflows holds workflow apply counts.
- `Credentials` (`*PromotionApplyCredentialCounts`) — tag ``json:"credentials,omitempty"``: Credentials holds credential apply counts.
- `DataTables` (`*PackageImportDataTablesSummary`) — tag ``json:"dataTables,omitempty"``: DataTables holds data table apply counts.
- `Folders` (`*PromotionApplyFolderCounts`) — tag ``json:"folders,omitempty"``: Folders holds folder apply counts.
- `Projects` (`*PromotionApplyProjectCounts`) — tag ``json:"projects,omitempty"``: Projects holds project apply counts.
- `Tags` (`*PromotionApplyTagCounts`) — tag ``json:"tags,omitempty"``: Tags holds tag apply counts.
- `Variables` (`*PromotionApplyVariableCounts`) — tag ``json:"variables,omitempty"``: Variables holds variable apply counts.

#### `type PromotionApplyCredentialCounts` (struct)

```go
type PromotionApplyCredentialCounts struct {
	// Matched is the count of matched credentials.
	Matched int `json:"matched,omitempty"`
	// Stubbed is the count of stubbed credentials.
	Stubbed int `json:"stubbed,omitempty"`
	// Updated is the count of updated credentials.
	Updated int `json:"updated,omitempty"`
}
```

PromotionApplyCredentialCounts holds credential counts in [PromotionApplyCounts].

**Campos:**

- `Matched` (`int`) — tag ``json:"matched,omitempty"``: Matched is the count of matched credentials.
- `Stubbed` (`int`) — tag ``json:"stubbed,omitempty"``: Stubbed is the count of stubbed credentials.
- `Updated` (`int`) — tag ``json:"updated,omitempty"``: Updated is the count of updated credentials.

#### `type PromotionApplyFolderCounts` (struct)

```go
type PromotionApplyFolderCounts struct {
	// Created is the count of created folders.
	Created int `json:"created,omitempty"`
	// Updated is the count of updated folders.
	Updated int `json:"updated,omitempty"`
	// Skipped is the count of skipped folders.
	Skipped int `json:"skipped,omitempty"`
	// Moved is the count of moved folders.
	Moved int `json:"moved,omitempty"`
	// Renamed is the count of renamed folders.
	Renamed int `json:"renamed,omitempty"`
	// Removed is the count of removed folders.
	Removed int `json:"removed,omitempty"`
}
```

PromotionApplyFolderCounts holds folder counts in [PromotionApplyCounts].

**Campos:**

- `Created` (`int`) — tag ``json:"created,omitempty"``: Created is the count of created folders.
- `Updated` (`int`) — tag ``json:"updated,omitempty"``: Updated is the count of updated folders.
- `Skipped` (`int`) — tag ``json:"skipped,omitempty"``: Skipped is the count of skipped folders.
- `Moved` (`int`) — tag ``json:"moved,omitempty"``: Moved is the count of moved folders.
- `Renamed` (`int`) — tag ``json:"renamed,omitempty"``: Renamed is the count of renamed folders.
- `Removed` (`int`) — tag ``json:"removed,omitempty"``: Removed is the count of removed folders.

#### `type PromotionApplyProjectCounts` (struct)

```go
type PromotionApplyProjectCounts struct {
	// Created is the count of created projects.
	Created int `json:"created,omitempty"`
	// Updated is the count of updated projects.
	Updated int `json:"updated,omitempty"`
	// Skipped is the count of skipped projects.
	Skipped int `json:"skipped,omitempty"`
	// Deleted is the count of deleted projects.
	Deleted int `json:"deleted,omitempty"`
}
```

PromotionApplyProjectCounts holds project counts in [PromotionApplyCounts].

**Campos:**

- `Created` (`int`) — tag ``json:"created,omitempty"``: Created is the count of created projects.
- `Updated` (`int`) — tag ``json:"updated,omitempty"``: Updated is the count of updated projects.
- `Skipped` (`int`) — tag ``json:"skipped,omitempty"``: Skipped is the count of skipped projects.
- `Deleted` (`int`) — tag ``json:"deleted,omitempty"``: Deleted is the count of deleted projects.

#### `type PromotionApplyRequest` (struct)

```go
type PromotionApplyRequest struct {
	// ExpectedPreviewRevision is the preview revision token from changes.
	ExpectedPreviewRevision string `json:"expectedPreviewRevision"`
	// ExpectedSource pins the expected environment, branch, and commit SHA.
	ExpectedSource PromotionExpectedSource `json:"expectedSource"`
	// ConfirmDestructiveChanges confirms destructive data table changes on continue.
	ConfirmDestructiveChanges *bool `json:"confirmDestructiveChanges,omitempty"`
	// ConfirmMissingDependencies confirms proceeding with missing dependencies on continue.
	ConfirmMissingDependencies *bool `json:"confirmMissingDependencies,omitempty"`
	// WorkflowIDs selects workflows for project-scoped apply.
	WorkflowIDs []string `json:"workflowIds,omitempty"`
	// CredentialIDs selects credentials for project-scoped apply.
	CredentialIDs []string `json:"credentialIds,omitempty"`
	// FolderIDs selects folders for project-scoped apply.
	FolderIDs []string `json:"folderIds,omitempty"`
}
```

PromotionApplyRequest holds parameters for [PromotionsService.ApplyPackage],
[PromotionsService.ContinueApplyPackage],
[PromotionsService.ApplyProjectSelection], and
[PromotionsService.ContinueApplyProjectSelection].

**Campos:**

- `ExpectedPreviewRevision` (`string`) — tag ``json:"expectedPreviewRevision"``: ExpectedPreviewRevision is the preview revision token from changes.
- `ExpectedSource` (`PromotionExpectedSource`) — tag ``json:"expectedSource"``: ExpectedSource pins the expected environment, branch, and commit SHA.
- `ConfirmDestructiveChanges` (`*bool`) — tag ``json:"confirmDestructiveChanges,omitempty"``: ConfirmDestructiveChanges confirms destructive data table changes on continue.
- `ConfirmMissingDependencies` (`*bool`) — tag ``json:"confirmMissingDependencies,omitempty"``: ConfirmMissingDependencies confirms proceeding with missing dependencies on continue.
- `WorkflowIDs` (`[]string`) — tag ``json:"workflowIds,omitempty"``: WorkflowIDs selects workflows for project-scoped apply.
- `CredentialIDs` (`[]string`) — tag ``json:"credentialIds,omitempty"``: CredentialIDs selects credentials for project-scoped apply.
- `FolderIDs` (`[]string`) — tag ``json:"folderIds,omitempty"``: FolderIDs selects folders for project-scoped apply.

#### `type PromotionApplyResult` (struct)

```go
type PromotionApplyResult struct {
	// Status is "applied", "blocked", "source-changed", or "preview-changed".
	Status string `json:"status"`
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// Git holds the applied or inspected branch and commit SHA.
	Git *PromotionGitRef `json:"git,omitempty"`
	// Counts holds per-entity apply counts when Status is "applied".
	Counts *PromotionApplyCounts `json:"counts,omitempty"`
	// Check holds blocking conflicts when Status is "blocked".
	Check *PromotionApplyCheck `json:"check,omitempty"`
	// MissingDependencies lists missing dependencies when Status is "applied".
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies,omitempty"`
	// Warnings lists non-blocking apply warnings when Status is "applied".
	Warnings []PromotionApplyWarning `json:"warnings,omitempty"`
}
```

PromotionApplyResult is returned by apply and continue-apply operations.
Status distinguishes between "applied", "blocked", "source-changed", and
"preview-changed".

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is "applied", "blocked", "source-changed", or "preview-changed".
- `EnvironmentID` (`string`) — tag ``json:"environmentId"``: EnvironmentID is the promotion environment UUID.
- `Git` (`*PromotionGitRef`) — tag ``json:"git,omitempty"``: Git holds the applied or inspected branch and commit SHA.
- `Counts` (`*PromotionApplyCounts`) — tag ``json:"counts,omitempty"``: Counts holds per-entity apply counts when Status is "applied".
- `Check` (`*PromotionApplyCheck`) — tag ``json:"check,omitempty"``: Check holds blocking conflicts when Status is "blocked".
- `MissingDependencies` (`[]PromotionMissingDependency`) — tag ``json:"missingDependencies,omitempty"``: MissingDependencies lists missing dependencies when Status is "applied".
- `Warnings` (`[]PromotionApplyWarning`) — tag ``json:"warnings,omitempty"``: Warnings lists non-blocking apply warnings when Status is "applied".

#### `type PromotionApplyTagCounts` (struct)

```go
type PromotionApplyTagCounts struct {
	// Created is the count of created tags.
	Created int `json:"created,omitempty"`
	// Matched is the count of matched tags.
	Matched int `json:"matched,omitempty"`
	// Reconciled is the count of reconciled tags.
	Reconciled int `json:"reconciled,omitempty"`
	// Renamed is the count of renamed tags.
	Renamed int `json:"renamed,omitempty"`
	// Skipped is the count of skipped tags.
	Skipped int `json:"skipped,omitempty"`
}
```

PromotionApplyTagCounts holds tag counts in [PromotionApplyCounts].

**Campos:**

- `Created` (`int`) — tag ``json:"created,omitempty"``: Created is the count of created tags.
- `Matched` (`int`) — tag ``json:"matched,omitempty"``: Matched is the count of matched tags.
- `Reconciled` (`int`) — tag ``json:"reconciled,omitempty"``: Reconciled is the count of reconciled tags.
- `Renamed` (`int`) — tag ``json:"renamed,omitempty"``: Renamed is the count of renamed tags.
- `Skipped` (`int`) — tag ``json:"skipped,omitempty"``: Skipped is the count of skipped tags.

#### `type PromotionApplyVariableCounts` (struct)

```go
type PromotionApplyVariableCounts struct {
	// Created is the count of created variables.
	Created int `json:"created,omitempty"`
	// Matched is the count of matched variables.
	Matched int `json:"matched,omitempty"`
	// Missing is the count of missing variables.
	Missing int `json:"missing,omitempty"`
	// Stubbed is the count of stubbed variables.
	Stubbed int `json:"stubbed,omitempty"`
	// Updated is the count of updated variables.
	Updated int `json:"updated,omitempty"`
}
```

PromotionApplyVariableCounts holds variable counts in [PromotionApplyCounts].

**Campos:**

- `Created` (`int`) — tag ``json:"created,omitempty"``: Created is the count of created variables.
- `Matched` (`int`) — tag ``json:"matched,omitempty"``: Matched is the count of matched variables.
- `Missing` (`int`) — tag ``json:"missing,omitempty"``: Missing is the count of missing variables.
- `Stubbed` (`int`) — tag ``json:"stubbed,omitempty"``: Stubbed is the count of stubbed variables.
- `Updated` (`int`) — tag ``json:"updated,omitempty"``: Updated is the count of updated variables.

#### `type PromotionApplyWarning` (struct)

```go
type PromotionApplyWarning struct {
	// Code is the warning code (for example, "variable-shadowed").
	Code string `json:"code"`
	// Kind is the affected resource kind (for example, "variable").
	Kind string `json:"kind"`
	// Name is the affected resource name.
	Name string `json:"name"`
	// Scope describes the shadowing scope.
	Scope *PromotionVariableScope `json:"scope,omitempty"`
	// Consumers lists consuming projects and workflows.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}
```

PromotionApplyWarning describes a non-blocking warning during apply (such as
a shadowed variable).

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the warning code (for example, "variable-shadowed").
- `Kind` (`string`) — tag ``json:"kind"``: Kind is the affected resource kind (for example, "variable").
- `Name` (`string`) — tag ``json:"name"``: Name is the affected resource name.
- `Scope` (`*PromotionVariableScope`) — tag ``json:"scope,omitempty"``: Scope describes the shadowing scope.
- `Consumers` (`[]PromotionConsumer`) — tag ``json:"consumers,omitempty"``: Consumers lists consuming projects and workflows.

#### `type PromotionApplyWorkflowCounts` (struct)

```go
type PromotionApplyWorkflowCounts struct {
	// Created is the count of created workflows.
	Created int `json:"created,omitempty"`
	// Updated is the count of updated workflows.
	Updated int `json:"updated,omitempty"`
	// Skipped is the count of skipped workflows.
	Skipped int `json:"skipped,omitempty"`
	// Moved is the count of moved workflows.
	Moved int `json:"moved,omitempty"`
	// Archived is the count of archived workflows.
	Archived int `json:"archived,omitempty"`
	// Deleted is the count of deleted workflows.
	Deleted int `json:"deleted,omitempty"`
	// Publishing holds workflow publishing counts.
	Publishing *PromotionApplyWorkflowPublishingCounts `json:"publishing,omitempty"`
}
```

PromotionApplyWorkflowCounts holds workflow counts in [PromotionApplyCounts].

**Campos:**

- `Created` (`int`) — tag ``json:"created,omitempty"``: Created is the count of created workflows.
- `Updated` (`int`) — tag ``json:"updated,omitempty"``: Updated is the count of updated workflows.
- `Skipped` (`int`) — tag ``json:"skipped,omitempty"``: Skipped is the count of skipped workflows.
- `Moved` (`int`) — tag ``json:"moved,omitempty"``: Moved is the count of moved workflows.
- `Archived` (`int`) — tag ``json:"archived,omitempty"``: Archived is the count of archived workflows.
- `Deleted` (`int`) — tag ``json:"deleted,omitempty"``: Deleted is the count of deleted workflows.
- `Publishing` (`*PromotionApplyWorkflowPublishingCounts`) — tag ``json:"publishing,omitempty"``: Publishing holds workflow publishing counts.

#### `type PromotionApplyWorkflowPublishingCounts` (struct)

```go
type PromotionApplyWorkflowPublishingCounts struct {
	// Published is the count of workflows published.
	Published int `json:"published,omitempty"`
	// Unpublished is the count of workflows unpublished.
	Unpublished int `json:"unpublished,omitempty"`
	// Unchanged is the count of workflows whose publish state did not change.
	Unchanged int `json:"unchanged,omitempty"`
	// Blocked is the count of workflows whose publishing was blocked.
	Blocked int `json:"blocked,omitempty"`
	// Failed is the count of workflows whose publishing failed.
	Failed int `json:"failed,omitempty"`
}
```

PromotionApplyWorkflowPublishingCounts holds publishing outcome counts for
applied workflows.

**Campos:**

- `Published` (`int`) — tag ``json:"published,omitempty"``: Published is the count of workflows published.
- `Unpublished` (`int`) — tag ``json:"unpublished,omitempty"``: Unpublished is the count of workflows unpublished.
- `Unchanged` (`int`) — tag ``json:"unchanged,omitempty"``: Unchanged is the count of workflows whose publish state did not change.
- `Blocked` (`int`) — tag ``json:"blocked,omitempty"``: Blocked is the count of workflows whose publishing was blocked.
- `Failed` (`int`) — tag ``json:"failed,omitempty"``: Failed is the count of workflows whose publishing failed.

#### `type PromotionBranch` (struct)

```go
type PromotionBranch struct {
	// Name is the branch name.
	Name string `json:"name"`
	// IsDefault reports whether this is the default branch.
	IsDefault bool `json:"isDefault"`
}
```

PromotionBranch represents a branch on a provider repository.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the branch name.
- `IsDefault` (`bool`) — tag ``json:"isDefault"``: IsDefault reports whether this is the default branch.

#### `type PromotionChangeBlocker` (struct)

```go
type PromotionChangeBlocker struct {
	// Code is "reviewOpen".
	Code string `json:"code"`
	// ReviewID is the blocking review identifier.
	ReviewID string `json:"reviewId"`
	// ViewerCanRead reports whether the caller can read the blocking review.
	ViewerCanRead bool `json:"viewerCanRead"`
}
```

PromotionChangeBlocker describes an open review blocking promotion changes.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is "reviewOpen".
- `ReviewID` (`string`) — tag ``json:"reviewId"``: ReviewID is the blocking review identifier.
- `ViewerCanRead` (`bool`) — tag ``json:"viewerCanRead"``: ViewerCanRead reports whether the caller can read the blocking review.

#### `type PromotionChangeDependency` (struct)

```go
type PromotionChangeDependency struct {
	// WorkflowKey is the workflow resource key.
	WorkflowKey string `json:"workflowKey"`
	// ResourceKey is the depended-upon resource key.
	ResourceKey string `json:"resourceKey"`
	// Included reports whether the dependency is already included.
	Included bool `json:"included"`
}
```

PromotionChangeDependency links a workflow key to a required resource key in
a change preview.

**Campos:**

- `WorkflowKey` (`string`) — tag ``json:"workflowKey"``: WorkflowKey is the workflow resource key.
- `ResourceKey` (`string`) — tag ``json:"resourceKey"``: ResourceKey is the depended-upon resource key.
- `Included` (`bool`) — tag ``json:"included"``: Included reports whether the dependency is already included.

#### `type PromotionChangeDetailsRequest` (struct)

```go
type PromotionChangeDetailsRequest struct {
	// Keys lists resource keys whose detailed before/after diffs are requested.
	Keys []string `json:"keys"`
	// CommitSHA optionally pins the Git commit SHA to inspect.
	CommitSHA string `json:"commitSha,omitempty"`
}
```

PromotionChangeDetailsRequest holds parameters for
[PromotionsService.GetInstanceApplyChangeDetails] and
[PromotionsService.GetProjectChangeDetails].

**Campos:**

- `Keys` (`[]string`) — tag ``json:"keys"``: Keys lists resource keys whose detailed before/after diffs are requested.
- `CommitSHA` (`string`) — tag ``json:"commitSha,omitempty"``: CommitSHA optionally pins the Git commit SHA to inspect.

#### `type PromotionChangeEnvironment` (struct)

```go
type PromotionChangeEnvironment struct {
	// Name is the environment display name.
	Name string `json:"name"`
	// ProviderType is "git" or "gitlab".
	ProviderType string `json:"providerType"`
	// CreateBranchOnPromotion reports whether promotion creates a branch.
	CreateBranchOnPromotion bool `json:"createBranchOnPromotion"`
}
```

PromotionChangeEnvironment summarizes the environment in a change preview.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the environment display name.
- `ProviderType` (`string`) — tag ``json:"providerType"``: ProviderType is "git" or "gitlab".
- `CreateBranchOnPromotion` (`bool`) — tag ``json:"createBranchOnPromotion"``: CreateBranchOnPromotion reports whether promotion creates a branch.

#### `type PromotionChangeSource` (struct)

```go
type PromotionChangeSource struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// BranchName is the Git branch name.
	BranchName string `json:"branchName"`
}
```

PromotionChangeSource identifies the source branch and environment of a
change preview.

**Campos:**

- `EnvironmentID` (`string`) — tag ``json:"environmentId"``: EnvironmentID is the promotion environment UUID.
- `BranchName` (`string`) — tag ``json:"branchName"``: BranchName is the Git branch name.

#### `type PromotionChangesResponse` (struct)

```go
type PromotionChangesResponse struct {
	// Revision is the preview revision token to pass back on apply/promote.
	Revision string `json:"revision"`
	// CommitSHA is the inspected Git commit SHA, if any.
	CommitSHA string `json:"commitSha,omitempty"`
	// Environment summarizes the promotion environment.
	Environment PromotionChangeEnvironment `json:"environment"`
	// Source identifies the source branch and environment.
	Source *PromotionChangeSource `json:"source,omitempty"`
	// Blocker is non-nil when an open review blocks changes.
	Blocker *PromotionChangeBlocker `json:"blocker,omitempty"`
	// Check holds apply conflict and binding checks.
	Check *PromotionApplyCheck `json:"check,omitempty"`
	// Resources lists changed resources.
	Resources []PromotionResource `json:"resources"`
	// Dependencies lists workflow-to-resource dependencies.
	Dependencies []PromotionChangeDependency `json:"dependencies,omitempty"`
	// MissingDependencies lists missing dependencies.
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies,omitempty"`
	// Warnings lists non-blocking dependency warnings.
	Warnings []PromotionDependencyWarning `json:"warnings,omitempty"`
}
```

PromotionChangesResponse is returned by
[PromotionsService.GetInstanceApplyChanges] and
[PromotionsService.GetProjectChanges].

**Campos:**

- `Revision` (`string`) — tag ``json:"revision"``: Revision is the preview revision token to pass back on apply/promote.
- `CommitSHA` (`string`) — tag ``json:"commitSha,omitempty"``: CommitSHA is the inspected Git commit SHA, if any.
- `Environment` (`PromotionChangeEnvironment`) — tag ``json:"environment"``: Environment summarizes the promotion environment.
- `Source` (`*PromotionChangeSource`) — tag ``json:"source,omitempty"``: Source identifies the source branch and environment.
- `Blocker` (`*PromotionChangeBlocker`) — tag ``json:"blocker,omitempty"``: Blocker is non-nil when an open review blocks changes.
- `Check` (`*PromotionApplyCheck`) — tag ``json:"check,omitempty"``: Check holds apply conflict and binding checks.
- `Resources` (`[]PromotionResource`) — tag ``json:"resources"``: Resources lists changed resources.
- `Dependencies` (`[]PromotionChangeDependency`) — tag ``json:"dependencies,omitempty"``: Dependencies lists workflow-to-resource dependencies.
- `MissingDependencies` (`[]PromotionMissingDependency`) — tag ``json:"missingDependencies,omitempty"``: MissingDependencies lists missing dependencies.
- `Warnings` (`[]PromotionDependencyWarning`) — tag ``json:"warnings,omitempty"``: Warnings lists non-blocking dependency warnings.

#### `type PromotionCheckoutStatus` (struct)

```go
type PromotionCheckoutStatus struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// Direction is "apply" or "promote".
	Direction string `json:"direction"`
	// BranchName is the checked-out branch name.
	BranchName string `json:"branchName"`
	// HasCheckout reports whether the checkout is active.
	HasCheckout bool `json:"hasCheckout"`
}
```

PromotionCheckoutStatus is returned by [PromotionsService.ConnectCheckout]
and [PromotionsService.DisconnectCheckout].

**Campos:**

- `EnvironmentID` (`string`) — tag ``json:"environmentId"``: EnvironmentID is the promotion environment UUID.
- `Direction` (`string`) — tag ``json:"direction"``: Direction is "apply" or "promote".
- `BranchName` (`string`) — tag ``json:"branchName"``: BranchName is the checked-out branch name.
- `HasCheckout` (`bool`) — tag ``json:"hasCheckout"``: HasCheckout reports whether the checkout is active.

#### `type PromotionConsumer` (struct)

```go
type PromotionConsumer struct {
	// Project identifies the consuming project.
	Project PromotionNamedRef `json:"project"`
	// Workflows lists consuming workflows.
	Workflows []PromotionNamedRef `json:"workflows"`
}
```

PromotionConsumer identifies workflows in a project that reference a
dependency or conflict.

**Campos:**

- `Project` (`PromotionNamedRef`) — tag ``json:"project"``: Project identifies the consuming project.
- `Workflows` (`[]PromotionNamedRef`) — tag ``json:"workflows"``: Workflows lists consuming workflows.

#### `type PromotionDataTableChange` (struct)

```go
type PromotionDataTableChange struct {
	// Kind is "add-column", "remove-column", "change-column-type",
	// "rename-column", "reorder-columns", or "rename-table".
	Kind string `json:"kind"`
	// Destructive reports whether the change may cause data loss.
	Destructive bool `json:"destructive"`
	// Column is the affected column name when applicable.
	Column string `json:"column,omitempty"`
	// Type is the column type for add/remove operations.
	Type string `json:"type,omitempty"`
	// From is the previous column type or name for change/rename operations.
	From string `json:"from,omitempty"`
	// To is the new column type or name for change/rename operations.
	To string `json:"to,omitempty"`
}
```

PromotionDataTableChange represents a single schema diff operation on a
promoted data table.

**Campos:**

- `Kind` (`string`) — tag ``json:"kind"``: Kind is "add-column", "remove-column", "change-column-type",
- `Destructive` (`bool`) — tag ``json:"destructive"``: Destructive reports whether the change may cause data loss.
- `Column` (`string`) — tag ``json:"column,omitempty"``: Column is the affected column name when applicable.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the column type for add/remove operations.
- `From` (`string`) — tag ``json:"from,omitempty"``: From is the previous column type or name for change/rename operations.
- `To` (`string`) — tag ``json:"to,omitempty"``: To is the new column type or name for change/rename operations.

#### `type PromotionDependencyWarning` (struct)

```go
type PromotionDependencyWarning struct {
	// Code is the warning code (for example, "missing-on-source").
	Code string `json:"code"`
	// ID is the dependency identifier.
	ID string `json:"id"`
	// Name is the dependency display name.
	Name string `json:"name"`
	// Kind is "credential", "variable", or "workflow".
	Kind string `json:"kind"`
	// Consumers lists consuming projects and workflows.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}
```

PromotionDependencyWarning describes a non-blocking dependency warning.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is the warning code (for example, "missing-on-source").
- `ID` (`string`) — tag ``json:"id"``: ID is the dependency identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the dependency display name.
- `Kind` (`string`) — tag ``json:"kind"``: Kind is "credential", "variable", or "workflow".
- `Consumers` (`[]PromotionConsumer`) — tag ``json:"consumers,omitempty"``: Consumers lists consuming projects and workflows.

#### `type PromotionEnvironment` (struct)

```go
type PromotionEnvironment struct {
	// ID is the unique environment UUID.
	ID string `json:"id,omitempty"`
	// Name is the environment display name.
	Name string `json:"name"`
	// Scope is "instance" or "projects".
	Scope string `json:"scope,omitempty"`
	// Direction is "apply" or "promote".
	Direction string `json:"direction,omitempty"`
	// ProviderID is the provider ID when creating or updating an environment.
	ProviderID string `json:"providerId,omitempty"`
	// Provider holds embedded provider metadata when returned.
	Provider *PromotionProvider `json:"provider,omitempty"`
	// Remote configures the Git remote.
	Remote PromotionRemote `json:"remote"`
	// Settings configures branch settings.
	Settings PromotionEnvironmentSettings `json:"settings"`
	// Projects lists projects bound to this environment.
	Projects []PromotionNamedRef `json:"projects,omitempty"`
	// Checkout holds local checkout status when returned on Get.
	Checkout *PromotionEnvironmentCheckout `json:"checkout,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PromotionEnvironment represents a configured promotion environment
(direction "apply" or "promote") (Enterprise).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique environment UUID.
- `Name` (`string`) — tag ``json:"name"``: Name is the environment display name.
- `Scope` (`string`) — tag ``json:"scope,omitempty"``: Scope is "instance" or "projects".
- `Direction` (`string`) — tag ``json:"direction,omitempty"``: Direction is "apply" or "promote".
- `ProviderID` (`string`) — tag ``json:"providerId,omitempty"``: ProviderID is the provider ID when creating or updating an environment.
- `Provider` (`*PromotionProvider`) — tag ``json:"provider,omitempty"``: Provider holds embedded provider metadata when returned.
- `Remote` (`PromotionRemote`) — tag ``json:"remote"``: Remote configures the Git remote.
- `Settings` (`PromotionEnvironmentSettings`) — tag ``json:"settings"``: Settings configures branch settings.
- `Projects` (`[]PromotionNamedRef`) — tag ``json:"projects,omitempty"``: Projects lists projects bound to this environment.
- `Checkout` (`*PromotionEnvironmentCheckout`) — tag ``json:"checkout,omitempty"``: Checkout holds local checkout status when returned on Get.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (e PromotionEnvironment) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [PromotionEnvironment] including any unknown fields preserved in Extra.

```go
func (e *PromotionEnvironment) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [PromotionEnvironment] and preserves unknown fields in Extra.

#### `type PromotionEnvironmentCheckout` (struct)

```go
type PromotionEnvironmentCheckout struct {
	// HasCheckout reports whether a local Git checkout exists.
	HasCheckout bool `json:"hasCheckout"`
	// MatchesEnvironment reports whether the checkout matches the configured remote.
	MatchesEnvironment bool `json:"matchesEnvironment"`
}
```

PromotionEnvironmentCheckout reports local checkout status for an environment.

**Campos:**

- `HasCheckout` (`bool`) — tag ``json:"hasCheckout"``: HasCheckout reports whether a local Git checkout exists.
- `MatchesEnvironment` (`bool`) — tag ``json:"matchesEnvironment"``: MatchesEnvironment reports whether the checkout matches the configured remote.

#### `type PromotionEnvironmentListOptions` (struct)

```go
type PromotionEnvironmentListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Scope filters by "instance" or "projects".
	Scope string
	// Direction filters by "apply" or "promote".
	Direction string
	// ProviderID filters by provider identifier.
	ProviderID string
}
```

PromotionEnvironmentListOptions configures
[PromotionsService.ListEnvironments].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Scope` (`string`): Scope filters by "instance" or "projects".
- `Direction` (`string`): Direction filters by "apply" or "promote".
- `ProviderID` (`string`): ProviderID filters by provider identifier.

#### `type PromotionEnvironmentProjectBinding` (struct)

```go
type PromotionEnvironmentProjectBinding struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// ProjectID is the bound project identifier.
	ProjectID string `json:"projectId"`
}
```

PromotionEnvironmentProjectBinding is returned by
[PromotionsService.AddProjectToEnvironment].

**Campos:**

- `EnvironmentID` (`string`) — tag ``json:"environmentId"``: EnvironmentID is the promotion environment UUID.
- `ProjectID` (`string`) — tag ``json:"projectId"``: ProjectID is the bound project identifier.

#### `type PromotionEnvironmentProjectsResponse` (struct)

```go
type PromotionEnvironmentProjectsResponse struct {
	// ProjectIDs lists the project IDs linked to the environment.
	ProjectIDs []string `json:"projectIds"`
}
```

PromotionEnvironmentProjectsResponse is returned by
[PromotionsService.GetEnvironmentProjects].

**Campos:**

- `ProjectIDs` (`[]string`) — tag ``json:"projectIds"``: ProjectIDs lists the project IDs linked to the environment.

#### `type PromotionEnvironmentSettings` (struct)

```go
type PromotionEnvironmentSettings struct {
	// BranchName is the target branch for "apply" environments.
	BranchName string `json:"branchName,omitempty"`
	// BaseBranchName is the base branch for "promote" environments.
	BaseBranchName string `json:"baseBranchName,omitempty"`
	// CreateBranchOnPromotion creates a new branch on promotion when true.
	CreateBranchOnPromotion *bool `json:"createBranchOnPromotion,omitempty"`
	// SchemaVersion is the settings schema version (1).
	SchemaVersion int `json:"schemaVersion"`
}
```

PromotionEnvironmentSettings holds branch settings for an "apply" or
"promote" promotion environment.

**Campos:**

- `BranchName` (`string`) — tag ``json:"branchName,omitempty"``: BranchName is the target branch for "apply" environments.
- `BaseBranchName` (`string`) — tag ``json:"baseBranchName,omitempty"``: BaseBranchName is the base branch for "promote" environments.
- `CreateBranchOnPromotion` (`*bool`) — tag ``json:"createBranchOnPromotion,omitempty"``: CreateBranchOnPromotion creates a new branch on promotion when true.
- `SchemaVersion` (`int`) — tag ``json:"schemaVersion"``: SchemaVersion is the settings schema version (1).

#### `type PromotionExpectedSource` (struct)

```go
type PromotionExpectedSource struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// BranchName is the expected Git branch name.
	BranchName string `json:"branchName"`
	// CommitSHA is the expected Git commit SHA.
	CommitSHA string `json:"commitSha"`
}
```

PromotionExpectedSource identifies the expected source environment, branch,
and commit when applying promoted changes.

**Campos:**

- `EnvironmentID` (`string`) — tag ``json:"environmentId"``: EnvironmentID is the promotion environment UUID.
- `BranchName` (`string`) — tag ``json:"branchName"``: BranchName is the expected Git branch name.
- `CommitSHA` (`string`) — tag ``json:"commitSha"``: CommitSHA is the expected Git commit SHA.

#### `type PromotionGitRef` (struct)

```go
type PromotionGitRef struct {
	// BranchName is the Git branch name.
	BranchName string `json:"branchName"`
	// CommitSHA is the Git commit hash.
	CommitSHA string `json:"commitSha"`
}
```

PromotionGitRef identifies a Git branch and commit SHA.

**Campos:**

- `BranchName` (`string`) — tag ``json:"branchName"``: BranchName is the Git branch name.
- `CommitSHA` (`string`) — tag ``json:"commitSha"``: CommitSHA is the Git commit hash.

#### `type PromotionMissingBinding` (struct)

```go
type PromotionMissingBinding struct {
	// Kind is "credential" or "variable".
	Kind string `json:"kind"`
	// SourceID is the source credential ID when Kind is "credential".
	SourceID string `json:"sourceId,omitempty"`
	// Name is the credential or variable name.
	Name string `json:"name"`
	// CredentialType is the credential type name when Kind is "credential".
	CredentialType string `json:"credentialType,omitempty"`
	// ExpressionData holds non-secret expression metadata for credential bindings.
	ExpressionData json.RawMessage `json:"expressionData,omitempty"`
	// OwnerProject identifies the owning project for credential bindings.
	OwnerProject *PromotionNamedRef `json:"ownerProject,omitempty"`
	// VariableType is the variable type ("string") when Kind is "variable".
	VariableType string `json:"variableType,omitempty"`
	// SourceValue is the source variable value when Kind is "variable".
	SourceValue string `json:"sourceValue,omitempty"`
	// Scope identifies whether the variable is global or project-scoped.
	Scope *PromotionVariableScope `json:"scope,omitempty"`
	// Consumers lists consuming projects and workflows.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}
```

PromotionMissingBinding represents a credential or variable binding required
before applying a promotion.

**Campos:**

- `Kind` (`string`) — tag ``json:"kind"``: Kind is "credential" or "variable".
- `SourceID` (`string`) — tag ``json:"sourceId,omitempty"``: SourceID is the source credential ID when Kind is "credential".
- `Name` (`string`) — tag ``json:"name"``: Name is the credential or variable name.
- `CredentialType` (`string`) — tag ``json:"credentialType,omitempty"``: CredentialType is the credential type name when Kind is "credential".
- `ExpressionData` (`json.RawMessage`) — tag ``json:"expressionData,omitempty"``: ExpressionData holds non-secret expression metadata for credential bindings.
- `OwnerProject` (`*PromotionNamedRef`) — tag ``json:"ownerProject,omitempty"``: OwnerProject identifies the owning project for credential bindings.
- `VariableType` (`string`) — tag ``json:"variableType,omitempty"``: VariableType is the variable type ("string") when Kind is "variable".
- `SourceValue` (`string`) — tag ``json:"sourceValue,omitempty"``: SourceValue is the source variable value when Kind is "variable".
- `Scope` (`*PromotionVariableScope`) — tag ``json:"scope,omitempty"``: Scope identifies whether the variable is global or project-scoped.
- `Consumers` (`[]PromotionConsumer`) — tag ``json:"consumers,omitempty"``: Consumers lists consuming projects and workflows.

#### `type PromotionMissingDependency` (struct)

```go
type PromotionMissingDependency struct {
	// ID is the dependency identifier.
	ID string `json:"id"`
	// Name is the dependency display name.
	Name string `json:"name"`
	// Kind is "credential", "variable", or "workflow".
	Kind string `json:"kind"`
	// CredentialType is set when Kind is "credential".
	CredentialType string `json:"credentialType,omitempty"`
	// Group categorizes the dependency ("needs-action", "outside-access", "other-project", "personal").
	Group string `json:"group,omitempty"`
	// Reason explains why the dependency is missing.
	Reason string `json:"reason,omitempty"`
	// Condition is "target-selected" or "target-not-selected".
	Condition string `json:"condition,omitempty"`
	// Accessible reports whether the caller can access the dependency.
	Accessible bool `json:"accessible,omitempty"`
	// Blocking reports whether the missing dependency blocks the operation.
	Blocking bool `json:"blocking,omitempty"`
	// Project identifies the owning project.
	Project *PromotionNamedRef `json:"project,omitempty"`
	// Consumers lists projects and workflows referencing this dependency.
	Consumers []PromotionConsumer `json:"consumers,omitempty"`
}
```

PromotionMissingDependency describes a dependency missing during promote or
apply.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the dependency identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the dependency display name.
- `Kind` (`string`) — tag ``json:"kind"``: Kind is "credential", "variable", or "workflow".
- `CredentialType` (`string`) — tag ``json:"credentialType,omitempty"``: CredentialType is set when Kind is "credential".
- `Group` (`string`) — tag ``json:"group,omitempty"``: Group categorizes the dependency ("needs-action", "outside-access", "other-project", "personal").
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason explains why the dependency is missing.
- `Condition` (`string`) — tag ``json:"condition,omitempty"``: Condition is "target-selected" or "target-not-selected".
- `Accessible` (`bool`) — tag ``json:"accessible,omitempty"``: Accessible reports whether the caller can access the dependency.
- `Blocking` (`bool`) — tag ``json:"blocking,omitempty"``: Blocking reports whether the missing dependency blocks the operation.
- `Project` (`*PromotionNamedRef`) — tag ``json:"project,omitempty"``: Project identifies the owning project.
- `Consumers` (`[]PromotionConsumer`) — tag ``json:"consumers,omitempty"``: Consumers lists projects and workflows referencing this dependency.

#### `type PromotionMissingProject` (struct)

```go
type PromotionMissingProject struct {
	// ID is the source project identifier.
	ID string `json:"id"`
	// Name is the project display name.
	Name string `json:"name"`
	// Description is the project description.
	Description string `json:"description,omitempty"`
	// Icon holds optional project icon metadata.
	Icon *ProjectIcon `json:"icon,omitempty"`
	// CustomTelemetryTags holds custom telemetry tags for the project.
	CustomTelemetryTags []TelemetryTag `json:"customTelemetryTags,omitempty"`
}
```

PromotionMissingProject describes a project present in a promotion branch
that does not yet exist locally.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the source project identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the project display name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the project description.
- `Icon` (`*ProjectIcon`) — tag ``json:"icon,omitempty"``: Icon holds optional project icon metadata.
- `CustomTelemetryTags` (`[]TelemetryTag`) — tag ``json:"customTelemetryTags,omitempty"``: CustomTelemetryTags holds custom telemetry tags for the project.

#### `type PromotionMissingProjectsResponse` (struct)

```go
type PromotionMissingProjectsResponse struct {
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// Git holds the branch and commit inspected.
	Git *PromotionGitRef `json:"git,omitempty"`
	// Data lists missing projects.
	Data []PromotionMissingProject `json:"data"`
}
```

PromotionMissingProjectsResponse is returned by
[PromotionsService.GetMissingProjects].

**Campos:**

- `EnvironmentID` (`string`) — tag ``json:"environmentId"``: EnvironmentID is the promotion environment UUID.
- `Git` (`*PromotionGitRef`) — tag ``json:"git,omitempty"``: Git holds the branch and commit inspected.
- `Data` (`[]PromotionMissingProject`) — tag ``json:"data"``: Data lists missing projects.

#### `type PromotionMovedResource` (struct)

```go
type PromotionMovedResource struct {
	// ID is the moved resource identifier.
	ID string `json:"id"`
	// Name is the moved resource display name.
	Name string `json:"name"`
	// Project is the target project in the promotion branch.
	Project PromotionNamedRef `json:"project"`
	// InstanceProject is the current local project on the instance.
	InstanceProject PromotionNamedRef `json:"instanceProject"`
	// ProjectExists reports whether the target project exists locally.
	ProjectExists bool `json:"projectExists,omitempty"`
}
```

PromotionMovedResource describes a workflow or folder that moved across
projects in a promotion apply preview.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the moved resource identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the moved resource display name.
- `Project` (`PromotionNamedRef`) — tag ``json:"project"``: Project is the target project in the promotion branch.
- `InstanceProject` (`PromotionNamedRef`) — tag ``json:"instanceProject"``: InstanceProject is the current local project on the instance.
- `ProjectExists` (`bool`) — tag ``json:"projectExists,omitempty"``: ProjectExists reports whether the target project exists locally.

#### `type PromotionNamedRef` (struct)

```go
type PromotionNamedRef struct {
	// ID is the resource identifier.
	ID string `json:"id"`
	// Name is the resource display name.
	Name string `json:"name"`
}
```

PromotionNamedRef identifies a project, workflow, or folder by ID and name.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the resource identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the resource display name.

#### `type PromotionPromoteCheckResponse` (struct)

```go
type PromotionPromoteCheckResponse struct {
	// Revision is the preview revision token.
	Revision string `json:"revision"`
	// MissingDependencies lists missing dependencies.
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies"`
	// Warnings lists non-blocking dependency warnings.
	Warnings []PromotionDependencyWarning `json:"warnings"`
}
```

PromotionPromoteCheckResponse is returned by
[PromotionsService.GetPromoteCheck].

**Campos:**

- `Revision` (`string`) — tag ``json:"revision"``: Revision is the preview revision token.
- `MissingDependencies` (`[]PromotionMissingDependency`) — tag ``json:"missingDependencies"``: MissingDependencies lists missing dependencies.
- `Warnings` (`[]PromotionDependencyWarning`) — tag ``json:"warnings"``: Warnings lists non-blocking dependency warnings.

#### `type PromotionPromoteCounts` (struct)

```go
type PromotionPromoteCounts struct {
	// Workflows is the number of promoted workflows.
	Workflows int `json:"workflows"`
	// Credentials is the number of promoted credentials.
	Credentials int `json:"credentials"`
	// DataTables is the number of promoted data tables.
	DataTables int `json:"dataTables"`
	// Folders is the number of promoted folders.
	Folders int `json:"folders"`
	// Tags is the number of promoted tags.
	Tags int `json:"tags"`
	// Variables is the number of promoted variables.
	Variables int `json:"variables"`
}
```

PromotionPromoteCounts holds per-entity counts for a completed promotion.

**Campos:**

- `Workflows` (`int`) — tag ``json:"workflows"``: Workflows is the number of promoted workflows.
- `Credentials` (`int`) — tag ``json:"credentials"``: Credentials is the number of promoted credentials.
- `DataTables` (`int`) — tag ``json:"dataTables"``: DataTables is the number of promoted data tables.
- `Folders` (`int`) — tag ``json:"folders"``: Folders is the number of promoted folders.
- `Tags` (`int`) — tag ``json:"tags"``: Tags is the number of promoted tags.
- `Variables` (`int`) — tag ``json:"variables"``: Variables is the number of promoted variables.

#### `type PromotionPromoteRequest` (struct)

```go
type PromotionPromoteRequest struct {
	// CommitMessage is the Git commit message for the promotion.
	CommitMessage string `json:"commitMessage"`
	// ExpectedPreviewRevision is the preview revision token from changes/check.
	ExpectedPreviewRevision string `json:"expectedPreviewRevision,omitempty"`
	// ConfirmMissingDependencies confirms promoting despite missing dependencies.
	ConfirmMissingDependencies *bool `json:"confirmMissingDependencies,omitempty"`
	// Force forces promotion when true (instance-level promote).
	Force *bool `json:"force,omitempty"`
	// WorkflowIDs selects workflows for project-scoped promote.
	WorkflowIDs []string `json:"workflowIds,omitempty"`
	// CredentialIDs selects credentials for project-scoped promote.
	CredentialIDs []string `json:"credentialIds,omitempty"`
	// FolderIDs selects folders for project-scoped promote.
	FolderIDs []string `json:"folderIds,omitempty"`
}
```

PromotionPromoteRequest holds parameters for
[PromotionsService.PromotePackage] and
[PromotionsService.PromoteProjectSelection].

**Campos:**

- `CommitMessage` (`string`) — tag ``json:"commitMessage"``: CommitMessage is the Git commit message for the promotion.
- `ExpectedPreviewRevision` (`string`) — tag ``json:"expectedPreviewRevision,omitempty"``: ExpectedPreviewRevision is the preview revision token from changes/check.
- `ConfirmMissingDependencies` (`*bool`) — tag ``json:"confirmMissingDependencies,omitempty"``: ConfirmMissingDependencies confirms promoting despite missing dependencies.
- `Force` (`*bool`) — tag ``json:"force,omitempty"``: Force forces promotion when true (instance-level promote).
- `WorkflowIDs` (`[]string`) — tag ``json:"workflowIds,omitempty"``: WorkflowIDs selects workflows for project-scoped promote.
- `CredentialIDs` (`[]string`) — tag ``json:"credentialIds,omitempty"``: CredentialIDs selects credentials for project-scoped promote.
- `FolderIDs` (`[]string`) — tag ``json:"folderIds,omitempty"``: FolderIDs selects folders for project-scoped promote.

#### `type PromotionPromoteResult` (struct)

```go
type PromotionPromoteResult struct {
	// Status is "promoted", "preview-changed", or "missing-dependencies".
	Status string `json:"status"`
	// EnvironmentID is the promotion environment UUID.
	EnvironmentID string `json:"environmentId"`
	// Git holds the created branch and commit SHA when Status is "promoted".
	Git *PromotionGitRef `json:"git,omitempty"`
	// Counts holds promoted entity counts when Status is "promoted".
	Counts *PromotionPromoteCounts `json:"counts,omitempty"`
	// Review holds review/MR metadata when reviews are enabled.
	Review *PromotionReviewRef `json:"review,omitempty"`
	// MissingDependencies lists missing dependencies.
	MissingDependencies []PromotionMissingDependency `json:"missingDependencies,omitempty"`
	// DependencyWarnings lists dependency warnings when Status is "missing-dependencies".
	DependencyWarnings []PromotionDependencyWarning `json:"dependencyWarnings,omitempty"`
	// Warnings lists non-blocking promotion warnings when Status is "promoted".
	Warnings []PromotionWarningLink `json:"warnings,omitempty"`
}
```

PromotionPromoteResult is returned by [PromotionsService.PromotePackage] and
[PromotionsService.PromoteProjectSelection]. Status distinguishes between
"promoted", "preview-changed", and "missing-dependencies".

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is "promoted", "preview-changed", or "missing-dependencies".
- `EnvironmentID` (`string`) — tag ``json:"environmentId"``: EnvironmentID is the promotion environment UUID.
- `Git` (`*PromotionGitRef`) — tag ``json:"git,omitempty"``: Git holds the created branch and commit SHA when Status is "promoted".
- `Counts` (`*PromotionPromoteCounts`) — tag ``json:"counts,omitempty"``: Counts holds promoted entity counts when Status is "promoted".
- `Review` (`*PromotionReviewRef`) — tag ``json:"review,omitempty"``: Review holds review/MR metadata when reviews are enabled.
- `MissingDependencies` (`[]PromotionMissingDependency`) — tag ``json:"missingDependencies,omitempty"``: MissingDependencies lists missing dependencies.
- `DependencyWarnings` (`[]PromotionDependencyWarning`) — tag ``json:"dependencyWarnings,omitempty"``: DependencyWarnings lists dependency warnings when Status is "missing-dependencies".
- `Warnings` (`[]PromotionWarningLink`) — tag ``json:"warnings,omitempty"``: Warnings lists non-blocking promotion warnings when Status is "promoted".

#### `type PromotionProvider` (struct)

```go
type PromotionProvider struct {
	// ID is the unique provider identifier.
	ID string `json:"id"`
	// Name is the provider display name.
	Name string `json:"name"`
	// Type is "git" or "gitlab".
	Type string `json:"type"`
	// AuthType is "ssh-key" or "token".
	AuthType string `json:"authType"`
	// Config holds provider-specific configuration.
	Config *PromotionProviderConfig `json:"config,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PromotionProvider represents a configured Git or GitLab provider for
environment promotions (Enterprise).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique provider identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the provider display name.
- `Type` (`string`) — tag ``json:"type"``: Type is "git" or "gitlab".
- `AuthType` (`string`) — tag ``json:"authType"``: AuthType is "ssh-key" or "token".
- `Config` (`*PromotionProviderConfig`) — tag ``json:"config,omitempty"``: Config holds provider-specific configuration.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p PromotionProvider) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [PromotionProvider] including any unknown fields preserved in Extra.

```go
func (p *PromotionProvider) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [PromotionProvider] and preserves unknown fields in Extra.

#### `type PromotionProviderAuth` (struct)

```go
type PromotionProviderAuth struct {
	// AuthType is "ssh-key" or "token".
	AuthType string `json:"authType"`
	// KeyType is "ed25519" or "rsa" when AuthType is "ssh-key".
	KeyType string `json:"keyType,omitempty"`
	// Username is the Git username when AuthType is "token".
	Username string `json:"username,omitempty"`
	// Password is the Git access token or password stored as [Secret].
	Password Secret `json:"password,omitzero"`
}
```

PromotionProviderAuth configures SSH key or token authentication when
creating or updating a [PromotionProvider]. Password uses [Secret] so it is
never logged or leaked in errors.

**Campos:**

- `AuthType` (`string`) — tag ``json:"authType"``: AuthType is "ssh-key" or "token".
- `KeyType` (`string`) — tag ``json:"keyType,omitempty"``: KeyType is "ed25519" or "rsa" when AuthType is "ssh-key".
- `Username` (`string`) — tag ``json:"username,omitempty"``: Username is the Git username when AuthType is "token".
- `Password` (`Secret`) — tag ``json:"password,omitzero"``: Password is the Git access token or password stored as [Secret].

#### `type PromotionProviderConfig` (struct)

```go
type PromotionProviderConfig struct {
	// SchemaVersion is the provider config schema version (1).
	SchemaVersion int `json:"schemaVersion,omitempty"`
	// BaseURL is the custom GitLab base URL, if any.
	BaseURL string `json:"baseUrl,omitempty"`
	// KeyType is the SSH key algorithm ("ed25519" or "rsa").
	KeyType string `json:"keyType,omitempty"`
	// PublicKey is the generated SSH public key (public material, not secret).
	PublicKey string `json:"publicKey,omitempty"`
}
```

PromotionProviderConfig holds configuration for a Git or GitLab promotion
provider.

**Campos:**

- `SchemaVersion` (`int`) — tag ``json:"schemaVersion,omitempty"``: SchemaVersion is the provider config schema version (1).
- `BaseURL` (`string`) — tag ``json:"baseUrl,omitempty"``: BaseURL is the custom GitLab base URL, if any.
- `KeyType` (`string`) — tag ``json:"keyType,omitempty"``: KeyType is the SSH key algorithm ("ed25519" or "rsa").
- `PublicKey` (`string`) — tag ``json:"publicKey,omitempty"``: PublicKey is the generated SSH public key (public material, not secret).

#### `type PromotionProviderCreate` (struct)

```go
type PromotionProviderCreate struct {
	// Name is the provider display name.
	Name string `json:"name"`
	// Type is "git" or "gitlab".
	Type string `json:"type"`
	// Auth holds SSH key or token credentials.
	Auth PromotionProviderAuth `json:"auth"`
	// Config holds optional provider configuration (such as GitLab baseUrl).
	Config *PromotionProviderConfig `json:"config,omitempty"`
}
```

PromotionProviderCreate holds parameters for
[PromotionsService.CreateProvider].

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the provider display name.
- `Type` (`string`) — tag ``json:"type"``: Type is "git" or "gitlab".
- `Auth` (`PromotionProviderAuth`) — tag ``json:"auth"``: Auth holds SSH key or token credentials.
- `Config` (`*PromotionProviderConfig`) — tag ``json:"config,omitempty"``: Config holds optional provider configuration (such as GitLab baseUrl).

#### `type PromotionProviderCreateResponse` (struct)

```go
type PromotionProviderCreateResponse struct {
	// Provider is the created provider.
	Provider PromotionProvider `json:"provider"`
	// PublicKey is the generated SSH public key when authType is "ssh-key".
	PublicKey string `json:"publicKey,omitempty"`
}
```

PromotionProviderCreateResponse is returned by
[PromotionsService.CreateProvider].

**Campos:**

- `Provider` (`PromotionProvider`) — tag ``json:"provider"``: Provider is the created provider.
- `PublicKey` (`string`) — tag ``json:"publicKey,omitempty"``: PublicKey is the generated SSH public key when authType is "ssh-key".

#### `type PromotionProviderUpdate` (struct)

```go
type PromotionProviderUpdate struct {
	// Name updates the provider display name.
	Name string `json:"name,omitempty"`
	// Auth updates provider credentials.
	Auth *PromotionProviderAuth `json:"auth,omitempty"`
	// Config updates provider configuration.
	Config *PromotionProviderConfig `json:"config,omitempty"`
}
```

PromotionProviderUpdate holds parameters for
[PromotionsService.UpdateProvider].

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name updates the provider display name.
- `Auth` (`*PromotionProviderAuth`) — tag ``json:"auth,omitempty"``: Auth updates provider credentials.
- `Config` (`*PromotionProviderConfig`) — tag ``json:"config,omitempty"``: Config updates provider configuration.

#### `type PromotionRemote` (struct)

```go
type PromotionRemote struct {
	// RemoteURL is the Git repository remote URL.
	RemoteURL string `json:"remoteUrl"`
	// RepositoryPath is the repository path within the provider, when returned.
	RepositoryPath string `json:"repositoryPath,omitempty"`
	// SchemaVersion is the remote schema version (1).
	SchemaVersion int `json:"schemaVersion"`
}
```

PromotionRemote configures the Git remote URL for a promotion environment.

**Campos:**

- `RemoteURL` (`string`) — tag ``json:"remoteUrl"``: RemoteURL is the Git repository remote URL.
- `RepositoryPath` (`string`) — tag ``json:"repositoryPath,omitempty"``: RepositoryPath is the repository path within the provider, when returned.
- `SchemaVersion` (`int`) — tag ``json:"schemaVersion"``: SchemaVersion is the remote schema version (1).

#### `type PromotionRepository` (struct)

```go
type PromotionRepository struct {
	// ID is the provider-specific repository identifier.
	ID string `json:"id"`
	// Name is the repository short name.
	Name string `json:"name"`
	// FullPath is the full namespace/repository path.
	FullPath string `json:"fullPath"`
	// RemoteURL is the cloneable remote URL.
	RemoteURL string `json:"remoteUrl"`
	// DefaultBranch is the repository default branch name, if known.
	DefaultBranch string `json:"defaultBranch,omitempty"`
}
```

PromotionRepository represents a Git repository discovered on a provider.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the provider-specific repository identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the repository short name.
- `FullPath` (`string`) — tag ``json:"fullPath"``: FullPath is the full namespace/repository path.
- `RemoteURL` (`string`) — tag ``json:"remoteUrl"``: RemoteURL is the cloneable remote URL.
- `DefaultBranch` (`string`) — tag ``json:"defaultBranch,omitempty"``: DefaultBranch is the repository default branch name, if known.

#### `type PromotionResource` (struct)

```go
type PromotionResource struct {
	// Key is the unique resource key in the preview.
	Key string `json:"key"`
	// ID is the resource identifier.
	ID string `json:"id"`
	// Name is the resource display name.
	Name string `json:"name"`
	// Type is "project", "folder", "workflow", "credential", "dataTable", "variable", or "tag".
	Type string `json:"type"`
	// Change is "added", "modified", "archived", "deleted", or "unchanged".
	Change string `json:"change"`
	// Selectable reports whether the resource can be individually selected.
	Selectable bool `json:"selectable"`
	// ParentKey is the parent resource key, if nested.
	ParentKey string `json:"parentKey,omitempty"`
	// PreviousID is the previous identifier if renamed or moved.
	PreviousID string `json:"previousId,omitempty"`
	// PreviousName is the previous name if renamed.
	PreviousName string `json:"previousName,omitempty"`
	// PreviousParentKey is the previous parent key if moved.
	PreviousParentKey string `json:"previousParentKey,omitempty"`
	// MovedFromProject identifies the origin project when moved.
	MovedFromProject *PromotionNamedRef `json:"movedFromProject,omitempty"`
	// MovedToProject identifies the destination project when moved.
	MovedToProject *PromotionNamedRef `json:"movedToProject,omitempty"`
	// Revision holds before and after revision hashes.
	Revision *PromotionResourceRevision `json:"revision,omitempty"`
}
```

PromotionResource represents one changed resource in a promotion preview.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key is the unique resource key in the preview.
- `ID` (`string`) — tag ``json:"id"``: ID is the resource identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the resource display name.
- `Type` (`string`) — tag ``json:"type"``: Type is "project", "folder", "workflow", "credential", "dataTable", "variable", or "tag".
- `Change` (`string`) — tag ``json:"change"``: Change is "added", "modified", "archived", "deleted", or "unchanged".
- `Selectable` (`bool`) — tag ``json:"selectable"``: Selectable reports whether the resource can be individually selected.
- `ParentKey` (`string`) — tag ``json:"parentKey,omitempty"``: ParentKey is the parent resource key, if nested.
- `PreviousID` (`string`) — tag ``json:"previousId,omitempty"``: PreviousID is the previous identifier if renamed or moved.
- `PreviousName` (`string`) — tag ``json:"previousName,omitempty"``: PreviousName is the previous name if renamed.
- `PreviousParentKey` (`string`) — tag ``json:"previousParentKey,omitempty"``: PreviousParentKey is the previous parent key if moved.
- `MovedFromProject` (`*PromotionNamedRef`) — tag ``json:"movedFromProject,omitempty"``: MovedFromProject identifies the origin project when moved.
- `MovedToProject` (`*PromotionNamedRef`) — tag ``json:"movedToProject,omitempty"``: MovedToProject identifies the destination project when moved.
- `Revision` (`*PromotionResourceRevision`) — tag ``json:"revision,omitempty"``: Revision holds before and after revision hashes.

#### `type PromotionResourceDetail` (struct)

```go
type PromotionResourceDetail struct {
	// Key is the unique resource key.
	Key string `json:"key"`
	// Type is "project", "folder", "workflow", "credential", "dataTable", "variable", or "tag".
	Type string `json:"type"`
	// Revision holds before and after revision hashes.
	Revision *PromotionResourceRevision `json:"revision,omitempty"`
	// Before holds the resource state before the change.
	Before *PromotionResourceSnapshot `json:"before,omitempty"`
	// After holds the resource state after the change.
	After *PromotionResourceSnapshot `json:"after,omitempty"`
	// DataTableChanges lists structured column/table diff operations when Type is "dataTable".
	DataTableChanges []PromotionDataTableChange `json:"dataTableChanges,omitempty"`
	// ValueHidden reports whether variable values were hidden when Type is "variable".
	ValueHidden bool `json:"valueHidden,omitempty"`
}
```

PromotionResourceDetail represents the detailed before/after diff for one
promoted resource (project, folder, workflow, credential, dataTable,
variable, or tag).

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key is the unique resource key.
- `Type` (`string`) — tag ``json:"type"``: Type is "project", "folder", "workflow", "credential", "dataTable", "variable", or "tag".
- `Revision` (`*PromotionResourceRevision`) — tag ``json:"revision,omitempty"``: Revision holds before and after revision hashes.
- `Before` (`*PromotionResourceSnapshot`) — tag ``json:"before,omitempty"``: Before holds the resource state before the change.
- `After` (`*PromotionResourceSnapshot`) — tag ``json:"after,omitempty"``: After holds the resource state after the change.
- `DataTableChanges` (`[]PromotionDataTableChange`) — tag ``json:"dataTableChanges,omitempty"``: DataTableChanges lists structured column/table diff operations when Type is "dataTable".
- `ValueHidden` (`bool`) — tag ``json:"valueHidden,omitempty"``: ValueHidden reports whether variable values were hidden when Type is "variable".

#### `type PromotionResourceDetailsResponse` (struct)

```go
type PromotionResourceDetailsResponse struct {
	// Details holds per-resource diff details.
	Details []PromotionResourceDetail `json:"details"`
	// MissingKeys lists requested keys that were not found.
	MissingKeys []string `json:"missingKeys,omitempty"`
}
```

PromotionResourceDetailsResponse is returned by
[PromotionsService.GetInstanceApplyChangeDetails] and
[PromotionsService.GetProjectChangeDetails].

**Campos:**

- `Details` (`[]PromotionResourceDetail`) — tag ``json:"details"``: Details holds per-resource diff details.
- `MissingKeys` (`[]string`) — tag ``json:"missingKeys,omitempty"``: MissingKeys lists requested keys that were not found.

#### `type PromotionResourceRevision` (struct)

```go
type PromotionResourceRevision struct {
	// Before is the revision hash before the change.
	Before string `json:"before,omitempty"`
	// After is the revision hash after the change.
	After string `json:"after,omitempty"`
}
```

PromotionResourceRevision holds before/after revision hashes for a resource.

**Campos:**

- `Before` (`string`) — tag ``json:"before,omitempty"``: Before is the revision hash before the change.
- `After` (`string`) — tag ``json:"after,omitempty"``: After is the revision hash after the change.

#### `type PromotionResourceSnapshot` (struct)

```go
type PromotionResourceSnapshot struct {
	// ID is the resource identifier.
	ID string `json:"id,omitempty"`
	// Name is the resource display name.
	Name string `json:"name,omitempty"`
	// Description is the optional description.
	Description string `json:"description,omitempty"`
	// Type is the credential or variable type when applicable.
	Type string `json:"type,omitempty"`
	// ResourceType is "workflow" or "agent" for folder snapshots.
	ResourceType string `json:"resourceType,omitempty"`
	// ParentFolderID is the parent folder identifier for workflows and folders.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// IsArchived reports whether a workflow snapshot is archived.
	IsArchived bool `json:"isArchived,omitempty"`
	// TagIDs lists tag IDs attached to a workflow snapshot.
	TagIDs []string `json:"tagIds,omitempty"`
	// Nodes holds workflow nodes when inspecting a workflow diff.
	Nodes []WorkflowNode `json:"nodes,omitempty"`
	// Connections holds workflow connections when inspecting a workflow diff.
	Connections json.RawMessage `json:"connections,omitempty"`
	// NodeGroups holds workflow node groups when inspecting a workflow diff.
	NodeGroups []WorkflowNodeGroup `json:"nodeGroups,omitempty"`
	// Settings holds workflow settings when inspecting a workflow diff.
	Settings json.RawMessage `json:"settings,omitempty"`
	// Data holds non-secret credential data when inspecting a credential diff.
	Data json.RawMessage `json:"data,omitempty"`
	// DataIsComplete reports whether all credential fields are present.
	DataIsComplete bool `json:"dataIsComplete,omitempty"`
	// OmittedFields lists redacted credential field names.
	OmittedFields []string `json:"omittedFields,omitempty"`
	// Columns holds data table columns when inspecting a data table diff.
	Columns []DataTableColumn `json:"columns,omitempty"`
	// Value holds the variable value when inspecting a variable diff.
	Value string `json:"value,omitempty"`
	// Icon holds project icon metadata when inspecting a project diff.
	Icon *ProjectIcon `json:"icon,omitempty"`
	// CustomTelemetryTags holds project telemetry tags when inspecting a project diff.
	CustomTelemetryTags []TelemetryTag `json:"customTelemetryTags,omitempty"`
}
```

PromotionResourceSnapshot holds the before or after state of a promoted
resource (project, folder, workflow, credential, dataTable, variable, or tag).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the resource identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the resource display name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional description.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the credential or variable type when applicable.
- `ResourceType` (`string`) — tag ``json:"resourceType,omitempty"``: ResourceType is "workflow" or "agent" for folder snapshots.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the parent folder identifier for workflows and folders.
- `IsArchived` (`bool`) — tag ``json:"isArchived,omitempty"``: IsArchived reports whether a workflow snapshot is archived.
- `TagIDs` (`[]string`) — tag ``json:"tagIds,omitempty"``: TagIDs lists tag IDs attached to a workflow snapshot.
- `Nodes` (`[]WorkflowNode`) — tag ``json:"nodes,omitempty"``: Nodes holds workflow nodes when inspecting a workflow diff.
- `Connections` (`json.RawMessage`) — tag ``json:"connections,omitempty"``: Connections holds workflow connections when inspecting a workflow diff.
- `NodeGroups` (`[]WorkflowNodeGroup`) — tag ``json:"nodeGroups,omitempty"``: NodeGroups holds workflow node groups when inspecting a workflow diff.
- `Settings` (`json.RawMessage`) — tag ``json:"settings,omitempty"``: Settings holds workflow settings when inspecting a workflow diff.
- `Data` (`json.RawMessage`) — tag ``json:"data,omitempty"``: Data holds non-secret credential data when inspecting a credential diff.
- `DataIsComplete` (`bool`) — tag ``json:"dataIsComplete,omitempty"``: DataIsComplete reports whether all credential fields are present.
- `OmittedFields` (`[]string`) — tag ``json:"omittedFields,omitempty"``: OmittedFields lists redacted credential field names.
- `Columns` (`[]DataTableColumn`) — tag ``json:"columns,omitempty"``: Columns holds data table columns when inspecting a data table diff.
- `Value` (`string`) — tag ``json:"value,omitempty"``: Value holds the variable value when inspecting a variable diff.
- `Icon` (`*ProjectIcon`) — tag ``json:"icon,omitempty"``: Icon holds project icon metadata when inspecting a project diff.
- `CustomTelemetryTags` (`[]TelemetryTag`) — tag ``json:"customTelemetryTags,omitempty"``: CustomTelemetryTags holds project telemetry tags when inspecting a project diff.

#### `type PromotionReview` (struct)

```go
type PromotionReview struct {
	// ID is the unique review UUID.
	ID string `json:"id"`
	// Title is the review title.
	Title string `json:"title,omitempty"`
	// State is "open" or "closed".
	State string `json:"state"`
	// ReviewState is "open", "changes_requested", "merged", or "closed".
	ReviewState string `json:"reviewState"`
	// ReviewType is the provider review type (for example, "gitlab").
	ReviewType string `json:"reviewType"`
	// EnvironmentName is the promotion environment display name.
	EnvironmentName string `json:"environmentName,omitempty"`
	// BranchName is the Git branch name for the review.
	BranchName string `json:"branchName,omitempty"`
	// HeadCommitSHA is the latest commit SHA on the review branch.
	HeadCommitSHA string `json:"headCommitSha,omitempty"`
	// RunCommitSHA is the commit SHA evaluated in the last run.
	RunCommitSHA string `json:"runCommitSha,omitempty"`
	// HasConflicts reports whether the review has Git merge conflicts.
	HasConflicts bool `json:"hasConflicts"`
	// RemoteError holds a provider connectivity error code, if any.
	RemoteError string `json:"remoteError,omitempty"`
	// WebURL is the browser URL of the review on the Git provider.
	WebURL string `json:"webUrl,omitempty"`
	// Requester is the user who opened the review.
	Requester *PromotionReviewUser `json:"requester,omitempty"`
	// Approver is the user who approved the review, if any.
	Approver *PromotionReviewUser `json:"approver,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PromotionReview represents a promotion review / merge request (v3+,
Enterprise).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique review UUID.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the review title.
- `State` (`string`) — tag ``json:"state"``: State is "open" or "closed".
- `ReviewState` (`string`) — tag ``json:"reviewState"``: ReviewState is "open", "changes_requested", "merged", or "closed".
- `ReviewType` (`string`) — tag ``json:"reviewType"``: ReviewType is the provider review type (for example, "gitlab").
- `EnvironmentName` (`string`) — tag ``json:"environmentName,omitempty"``: EnvironmentName is the promotion environment display name.
- `BranchName` (`string`) — tag ``json:"branchName,omitempty"``: BranchName is the Git branch name for the review.
- `HeadCommitSHA` (`string`) — tag ``json:"headCommitSha,omitempty"``: HeadCommitSHA is the latest commit SHA on the review branch.
- `RunCommitSHA` (`string`) — tag ``json:"runCommitSha,omitempty"``: RunCommitSHA is the commit SHA evaluated in the last run.
- `HasConflicts` (`bool`) — tag ``json:"hasConflicts"``: HasConflicts reports whether the review has Git merge conflicts.
- `RemoteError` (`string`) — tag ``json:"remoteError,omitempty"``: RemoteError holds a provider connectivity error code, if any.
- `WebURL` (`string`) — tag ``json:"webUrl,omitempty"``: WebURL is the browser URL of the review on the Git provider.
- `Requester` (`*PromotionReviewUser`) — tag ``json:"requester,omitempty"``: Requester is the user who opened the review.
- `Approver` (`*PromotionReviewUser`) — tag ``json:"approver,omitempty"``: Approver is the user who approved the review, if any.
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp string.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp string.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (r PromotionReview) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [PromotionReview] including any unknown fields preserved in Extra.

```go
func (r *PromotionReview) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [PromotionReview] and preserves unknown fields in Extra.

#### `type PromotionReviewListOptions` (struct)

```go
type PromotionReviewListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// State filters reviews by "open" or "closed".
	State string
}
```

PromotionReviewListOptions configures [PromotionsService.ListReviews].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `State` (`string`): State filters reviews by "open" or "closed".

#### `type PromotionReviewRef` (struct)

```go
type PromotionReviewRef struct {
	// ReviewID is the review identifier.
	ReviewID string `json:"reviewId"`
	// Number is the provider merge/pull request number.
	Number int `json:"number"`
	// WebURL is the browser URL of the review.
	WebURL string `json:"webUrl"`
}
```

PromotionReviewRef links a completed promotion to its created review/MR.

**Campos:**

- `ReviewID` (`string`) — tag ``json:"reviewId"``: ReviewID is the review identifier.
- `Number` (`int`) — tag ``json:"number"``: Number is the provider merge/pull request number.
- `WebURL` (`string`) — tag ``json:"webUrl"``: WebURL is the browser URL of the review.

#### `type PromotionReviewUser` (struct)

```go
type PromotionReviewUser struct {
	// ID is the user identifier.
	ID string `json:"id"`
	// Email is the user email address.
	Email string `json:"email,omitempty"`
	// FirstName is the user first name.
	FirstName string `json:"firstName,omitempty"`
	// LastName is the user last name.
	LastName string `json:"lastName,omitempty"`
}
```

PromotionReviewUser summarizes the requester or approver of a promotion
review.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the user identifier.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the user email address.
- `FirstName` (`string`) — tag ``json:"firstName,omitempty"``: FirstName is the user first name.
- `LastName` (`string`) — tag ``json:"lastName,omitempty"``: LastName is the user last name.

#### `type PromotionSearchOptions` (struct)

```go
type PromotionSearchOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Search filters repositories or branches by substring.
	Search string
}
```

PromotionSearchOptions configures paginated search on provider repositories
and branches.

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Search` (`string`): Search filters repositories or branches by substring.

#### `type PromotionSettings` (struct)

```go
type PromotionSettings struct {
	// ProjectEnvironments enables project-level promotion environments.
	ProjectEnvironments *bool `json:"projectEnvironments,omitempty"`
	// ReviewsEnabled enables promotion reviews.
	ReviewsEnabled *bool `json:"reviewsEnabled,omitempty"`
	// RequireApproval is "whenConfigured" or "alwaysRequired".
	RequireApproval string `json:"requireApproval,omitempty"`
	// WhoCanPromote is "instanceAdmins", "projectAdmins", or "projectAdminsAndEditors".
	WhoCanPromote string `json:"whoCanPromote,omitempty"`
	// WhoCanApply is "instanceAdmins", "projectAdmins", or "projectAdminsAndEditors".
	WhoCanApply string `json:"whoCanApply,omitempty"`
	// WhoCanApprove is "instanceAdmins", "projectAdmins", or "projectAdminsAndEditors".
	WhoCanApprove string `json:"whoCanApprove,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PromotionSettings configures instance-wide promotion permissions and review
requirements (Enterprise).

**Campos:**

- `ProjectEnvironments` (`*bool`) — tag ``json:"projectEnvironments,omitempty"``: ProjectEnvironments enables project-level promotion environments.
- `ReviewsEnabled` (`*bool`) — tag ``json:"reviewsEnabled,omitempty"``: ReviewsEnabled enables promotion reviews.
- `RequireApproval` (`string`) — tag ``json:"requireApproval,omitempty"``: RequireApproval is "whenConfigured" or "alwaysRequired".
- `WhoCanPromote` (`string`) — tag ``json:"whoCanPromote,omitempty"``: WhoCanPromote is "instanceAdmins", "projectAdmins", or "projectAdminsAndEditors".
- `WhoCanApply` (`string`) — tag ``json:"whoCanApply,omitempty"``: WhoCanApply is "instanceAdmins", "projectAdmins", or "projectAdminsAndEditors".
- `WhoCanApprove` (`string`) — tag ``json:"whoCanApprove,omitempty"``: WhoCanApprove is "instanceAdmins", "projectAdmins", or "projectAdminsAndEditors".
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s PromotionSettings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [PromotionSettings] including any unknown fields preserved in Extra.

```go
func (s *PromotionSettings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [PromotionSettings] and preserves unknown fields in Extra.

#### `type PromotionVariableScope` (struct)

```go
type PromotionVariableScope struct {
	// Kind is "global" or "project".
	Kind string `json:"kind"`
	// Project is set when Kind is "project".
	Project *PromotionNamedRef `json:"project,omitempty"`
}
```

PromotionVariableScope describes whether a variable is global or project
scoped.

**Campos:**

- `Kind` (`string`) — tag ``json:"kind"``: Kind is "global" or "project".
- `Project` (`*PromotionNamedRef`) — tag ``json:"project,omitempty"``: Project is set when Kind is "project".

#### `type PromotionWarningLink` (struct)

```go
type PromotionWarningLink struct {
	// Message is the warning text.
	Message string `json:"message"`
	// LinkURL is an optional documentation or detail URL.
	LinkURL string `json:"linkUrl,omitempty"`
}
```

PromotionWarningLink represents a warning with an optional help URL.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message is the warning text.
- `LinkURL` (`string`) — tag ``json:"linkUrl,omitempty"``: LinkURL is an optional documentation or detail URL.

#### `type PromotionsService` (struct)

```go
type PromotionsService struct {
	// client is the owning SDK client.
	client *Client
}
```

PromotionsService provides operations on environment promotions, Git
providers, project bindings, change previews, reviews, and promotion
settings. Requires a paid n8n Enterprise license (reviews and several
environment operations are n8n v3+).

**Métodos:**

```go
func (s *PromotionsService) AddProjectToEnvironment(ctx context.Context, environmentID, projectID string, opts ...CallOption) (*PromotionEnvironmentProjectBinding, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `projectID string`, `opts ...CallOption`
- **Retornos:** `*PromotionEnvironmentProjectBinding`, `*Response`, `error`

AddProjectToEnvironment binds a project to a promotion environment (Enterprise).

```go
func (s *PromotionsService) ApplyPackage(ctx context.Context, environmentID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `in PromotionApplyRequest`, `opts ...CallOption`
- **Retornos:** `*PromotionApplyResult`, `*Response`, `error`

ApplyPackage applies promoted changes to an instance environment (Enterprise).
Because apply mutates workflows and credentials, it is never retried
automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *PromotionsService) ApplyProjectSelection(ctx context.Context, projectID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `in PromotionApplyRequest`, `opts ...CallOption`
- **Retornos:** `*PromotionApplyResult`, `*Response`, `error`

ApplyProjectSelection applies selected promoted resources to a project (Enterprise).
Never retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *PromotionsService) ConnectCheckout(ctx context.Context, environmentID string, opts ...CallOption) (*PromotionCheckoutStatus, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `opts ...CallOption`
- **Retornos:** `*PromotionCheckoutStatus`, `*Response`, `error`

ConnectCheckout initializes or connects the local Git checkout for an
environment (Enterprise).

```go
func (s *PromotionsService) ContinueApplyPackage(ctx context.Context, environmentID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `in PromotionApplyRequest`, `opts ...CallOption`
- **Retornos:** `*PromotionApplyResult`, `*Response`, `error`

ContinueApplyPackage continues an instance apply after confirming warnings or
destructive changes (Enterprise). Never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *PromotionsService) ContinueApplyProjectSelection(ctx context.Context, projectID string, in PromotionApplyRequest, opts ...CallOption) (*PromotionApplyResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `in PromotionApplyRequest`, `opts ...CallOption`
- **Retornos:** `*PromotionApplyResult`, `*Response`, `error`

ContinueApplyProjectSelection continues a project-scoped apply after
confirming warnings or destructive changes (Enterprise). Never retried
automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *PromotionsService) CreateEnvironment(ctx context.Context, in PromotionEnvironment, opts ...CallOption) (*PromotionEnvironment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PromotionEnvironment`, `opts ...CallOption`
- **Retornos:** `*PromotionEnvironment`, `*Response`, `error`

CreateEnvironment creates a new promotion environment (Enterprise).
Read-only fields and Extra on in are omitted.

```go
func (s *PromotionsService) CreateProvider(ctx context.Context, in PromotionProviderCreate, opts ...CallOption) (*PromotionProviderCreateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PromotionProviderCreate`, `opts ...CallOption`
- **Retornos:** `*PromotionProviderCreateResponse`, `*Response`, `error`

CreateProvider creates a new Git promotion provider (Enterprise).

```go
func (s *PromotionsService) DeleteEnvironment(ctx context.Context, environmentID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

DeleteEnvironment permanently deletes a promotion environment (Enterprise).
This operation deletes configuration and is never retried automatically
unless [WithIdempotencyKey] is supplied.

```go
func (s *PromotionsService) DeleteProvider(ctx context.Context, providerID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `providerID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

DeleteProvider permanently deletes a Git promotion provider (Enterprise).
Never retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *PromotionsService) DisconnectCheckout(ctx context.Context, environmentID string, opts ...CallOption) (*PromotionCheckoutStatus, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `opts ...CallOption`
- **Retornos:** `*PromotionCheckoutStatus`, `*Response`, `error`

DisconnectCheckout disconnects the local Git checkout for an environment (Enterprise).

```go
func (s *PromotionsService) GetEnvironment(ctx context.Context, environmentID string) (*PromotionEnvironment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`
- **Retornos:** `*PromotionEnvironment`, `*Response`, `error`

GetEnvironment retrieves a promotion environment by UUID (Enterprise).

```go
func (s *PromotionsService) GetEnvironmentProjects(ctx context.Context, environmentID string) (*PromotionEnvironmentProjectsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`
- **Retornos:** `*PromotionEnvironmentProjectsResponse`, `*Response`, `error`

GetEnvironmentProjects returns the project IDs linked to an environment (Enterprise).

```go
func (s *PromotionsService) GetInstanceApplyChangeDetails(ctx context.Context, environmentID string, in PromotionChangeDetailsRequest, opts ...CallOption) (*PromotionResourceDetailsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `in PromotionChangeDetailsRequest`, `opts ...CallOption`
- **Retornos:** `*PromotionResourceDetailsResponse`, `*Response`, `error`

GetInstanceApplyChangeDetails fetches detailed diffs for selected keys in an
environment apply preview (Enterprise).

```go
func (s *PromotionsService) GetInstanceApplyChanges(ctx context.Context, environmentID string) (*PromotionChangesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`
- **Retornos:** `*PromotionChangesResponse`, `*Response`, `error`

GetInstanceApplyChanges previews pending apply changes for an environment (Enterprise).

```go
func (s *PromotionsService) GetMissingProjects(ctx context.Context, environmentID string) (*PromotionMissingProjectsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`
- **Retornos:** `*PromotionMissingProjectsResponse`, `*Response`, `error`

GetMissingProjects returns projects referenced in the environment branch that
do not exist locally (Enterprise).

```go
func (s *PromotionsService) GetProjectChangeDetails(ctx context.Context, projectID, direction string, in PromotionChangeDetailsRequest, opts ...CallOption) (*PromotionResourceDetailsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `direction string`, `in PromotionChangeDetailsRequest`, `opts ...CallOption`
- **Retornos:** `*PromotionResourceDetailsResponse`, `*Response`, `error`

GetProjectChangeDetails fetches detailed diffs for selected keys in a project
promotion preview (Enterprise).

```go
func (s *PromotionsService) GetProjectChanges(ctx context.Context, projectID, direction string) (*PromotionChangesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `direction string`
- **Retornos:** `*PromotionChangesResponse`, `*Response`, `error`

GetProjectChanges previews pending project promotion changes for direction
("apply" or "promote") (Enterprise).

```go
func (s *PromotionsService) GetPromoteCheck(ctx context.Context, environmentID string) (*PromotionPromoteCheckResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`
- **Retornos:** `*PromotionPromoteCheckResponse`, `*Response`, `error`

GetPromoteCheck checks for missing dependencies before promoting (Enterprise).

```go
func (s *PromotionsService) GetProvider(ctx context.Context, providerID string) (*PromotionProvider, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `providerID string`
- **Retornos:** `*PromotionProvider`, `*Response`, `error`

GetProvider retrieves a Git promotion provider by ID (Enterprise).

```go
func (s *PromotionsService) GetReview(ctx context.Context, reviewID string) (*PromotionReview, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `reviewID string`
- **Retornos:** `*PromotionReview`, `*Response`, `error`

GetReview retrieves a promotion review by UUID (v3+, Enterprise).

```go
func (s *PromotionsService) GetSettings(ctx context.Context) (*PromotionSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*PromotionSettings`, `*Response`, `error`

GetSettings retrieves global promotion settings (Enterprise).

```go
func (s *PromotionsService) ListEnvironments(ctx context.Context, opts PromotionEnvironmentListOptions) (Page[PromotionEnvironment], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PromotionEnvironmentListOptions`
- **Retornos:** `Page[PromotionEnvironment]`, `*Response`, `error`

ListEnvironments returns a page of promotion environments (Enterprise).

```go
func (s *PromotionsService) ListProviderRepositories(ctx context.Context, providerID string, opts PromotionSearchOptions) (Page[PromotionRepository], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `providerID string`, `opts PromotionSearchOptions`
- **Retornos:** `Page[PromotionRepository]`, `*Response`, `error`

ListProviderRepositories lists repositories accessible through a provider (Enterprise).

```go
func (s *PromotionsService) ListProviderRepositoryBranches(ctx context.Context, providerID, repositoryID string, opts PromotionSearchOptions) (Page[PromotionBranch], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `providerID string`, `repositoryID string`, `opts PromotionSearchOptions`
- **Retornos:** `Page[PromotionBranch]`, `*Response`, `error`

ListProviderRepositoryBranches lists branches of a provider repository (Enterprise).

```go
func (s *PromotionsService) ListProviders(ctx context.Context, opts ListOptions) (Page[PromotionProvider], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[PromotionProvider]`, `*Response`, `error`

ListProviders returns a page of Git promotion providers (Enterprise).

```go
func (s *PromotionsService) ListReviews(ctx context.Context, opts PromotionReviewListOptions) (Page[PromotionReview], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts PromotionReviewListOptions`
- **Retornos:** `Page[PromotionReview]`, `*Response`, `error`

ListReviews returns a page of promotion reviews (v3+, Enterprise).

```go
func (s *PromotionsService) PromotePackage(ctx context.Context, environmentID string, in PromotionPromoteRequest, opts ...CallOption) (*PromotionPromoteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `in PromotionPromoteRequest`, `opts ...CallOption`
- **Retornos:** `*PromotionPromoteResult`, `*Response`, `error`

PromotePackage promotes instance changes to the environment's Git repository (Enterprise).

```go
func (s *PromotionsService) PromoteProjectSelection(ctx context.Context, projectID string, in PromotionPromoteRequest, opts ...CallOption) (*PromotionPromoteResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `projectID string`, `in PromotionPromoteRequest`, `opts ...CallOption`
- **Retornos:** `*PromotionPromoteResult`, `*Response`, `error`

PromoteProjectSelection promotes selected project resources (Enterprise).

```go
func (s *PromotionsService) RemoveProjectFromEnvironment(ctx context.Context, environmentID, projectID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `projectID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

RemoveProjectFromEnvironment unbinds a project from a promotion environment (Enterprise).
Never retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *PromotionsService) UpdateEnvironment(ctx context.Context, environmentID string, in PromotionEnvironment, opts ...CallOption) (*PromotionEnvironment, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `environmentID string`, `in PromotionEnvironment`, `opts ...CallOption`
- **Retornos:** `*PromotionEnvironment`, `*Response`, `error`

UpdateEnvironment updates a promotion environment by UUID (Enterprise).
Read-only fields and Extra on in are omitted.

```go
func (s *PromotionsService) UpdateProvider(ctx context.Context, providerID string, in PromotionProviderUpdate, opts ...CallOption) (*PromotionProvider, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `providerID string`, `in PromotionProviderUpdate`, `opts ...CallOption`
- **Retornos:** `*PromotionProvider`, `*Response`, `error`

UpdateProvider updates a Git promotion provider by ID (Enterprise).

```go
func (s *PromotionsService) UpdateSettings(ctx context.Context, in PromotionSettings, opts ...CallOption) (*PromotionSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in PromotionSettings`, `opts ...CallOption`
- **Retornos:** `*PromotionSettings`, `*Response`, `error`

UpdateSettings updates global promotion settings (Enterprise). Root Extra
fields on in are omitted because the schema forbids additional properties.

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

#### `type RateLimitSettings` (struct)

```go
type RateLimitSettings struct {
	// Enabled enables or disables Public API rate limiting.
	Enabled bool `json:"enabled"`
	// GlobalReadLimit is the maximum read requests per global window.
	GlobalReadLimit int `json:"globalReadLimit"`
	// GlobalReadWindowSeconds is the global read window duration in seconds.
	GlobalReadWindowSeconds int `json:"globalReadWindowSeconds"`
	// GlobalWriteLimit is the maximum write requests per global window.
	GlobalWriteLimit int `json:"globalWriteLimit"`
	// GlobalWriteWindowSeconds is the global write window duration in seconds.
	GlobalWriteWindowSeconds int `json:"globalWriteWindowSeconds"`
	// EndpointReadLimit is the maximum read requests per endpoint window.
	EndpointReadLimit int `json:"endpointReadLimit"`
	// EndpointReadWindowSeconds is the endpoint read window duration in seconds.
	EndpointReadWindowSeconds int `json:"endpointReadWindowSeconds"`
	// EndpointWriteLimit is the maximum write requests per endpoint window.
	EndpointWriteLimit int `json:"endpointWriteLimit"`
	// EndpointWriteWindowSeconds is the endpoint write window duration in seconds.
	EndpointWriteWindowSeconds int `json:"endpointWriteWindowSeconds"`
	// EnvManagedFields lists fields currently controlled by environment variables.
	EnvManagedFields []string `json:"envManagedFields,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RateLimitSettings configures Public API rate limiting.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled enables or disables Public API rate limiting.
- `GlobalReadLimit` (`int`) — tag ``json:"globalReadLimit"``: GlobalReadLimit is the maximum read requests per global window.
- `GlobalReadWindowSeconds` (`int`) — tag ``json:"globalReadWindowSeconds"``: GlobalReadWindowSeconds is the global read window duration in seconds.
- `GlobalWriteLimit` (`int`) — tag ``json:"globalWriteLimit"``: GlobalWriteLimit is the maximum write requests per global window.
- `GlobalWriteWindowSeconds` (`int`) — tag ``json:"globalWriteWindowSeconds"``: GlobalWriteWindowSeconds is the global write window duration in seconds.
- `EndpointReadLimit` (`int`) — tag ``json:"endpointReadLimit"``: EndpointReadLimit is the maximum read requests per endpoint window.
- `EndpointReadWindowSeconds` (`int`) — tag ``json:"endpointReadWindowSeconds"``: EndpointReadWindowSeconds is the endpoint read window duration in seconds.
- `EndpointWriteLimit` (`int`) — tag ``json:"endpointWriteLimit"``: EndpointWriteLimit is the maximum write requests per endpoint window.
- `EndpointWriteWindowSeconds` (`int`) — tag ``json:"endpointWriteWindowSeconds"``: EndpointWriteWindowSeconds is the endpoint write window duration in seconds.
- `EnvManagedFields` (`[]string`) — tag ``json:"envManagedFields,omitempty"``: EnvManagedFields lists fields currently controlled by environment variables.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (r RateLimitSettings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [RateLimitSettings] including any unknown fields preserved in Extra.

```go
func (r *RateLimitSettings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [RateLimitSettings] and preserves unknown fields in Extra.

#### `type RedactionEnforcement` (struct)

```go
type RedactionEnforcement struct {
	// Floor is "off", "production", or "all".
	Floor string `json:"floor"`
}
```

RedactionEnforcement configures the execution data redaction floor.

**Campos:**

- `Floor` (`string`) — tag ``json:"floor"``: Floor is "off", "production", or "all".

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

Response holds metadata returned by an HTTP call to the n8n API.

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

#### `type Role` (struct)

```go
type Role struct {
	// Slug is the unique role slug identifier.
	Slug string `json:"slug,omitempty"`
	// DisplayName is the human-readable role name.
	DisplayName string `json:"displayName"`
	// Description is the optional role description.
	Description Nullable[string] `json:"description,omitzero"`
	// RoleType is "global" or "project".
	RoleType string `json:"roleType,omitempty"`
	// Scopes lists permission scopes granted by this role.
	Scopes []string `json:"scopes"`
	// SystemRole reports whether this is a built-in system role.
	SystemRole bool `json:"systemRole,omitempty"`
	// Licensed reports whether the role is enabled under the active license.
	Licensed bool `json:"licensed,omitempty"`
	// UsedByUsers is the count of users assigned to this role when withUsageCount is true.
	UsedByUsers int `json:"usedByUsers,omitempty"`
	// UsedByProjects is the count of projects using this role when withUsageCount is true.
	UsedByProjects int `json:"usedByProjects,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Role represents a global or project role in n8n (Enterprise).

**Campos:**

- `Slug` (`string`) — tag ``json:"slug,omitempty"``: Slug is the unique role slug identifier.
- `DisplayName` (`string`) — tag ``json:"displayName"``: DisplayName is the human-readable role name.
- `Description` (`Nullable[string]`) — tag ``json:"description,omitzero"``: Description is the optional role description.
- `RoleType` (`string`) — tag ``json:"roleType,omitempty"``: RoleType is "global" or "project".
- `Scopes` (`[]string`) — tag ``json:"scopes"``: Scopes lists permission scopes granted by this role.
- `SystemRole` (`bool`) — tag ``json:"systemRole,omitempty"``: SystemRole reports whether this is a built-in system role.
- `Licensed` (`bool`) — tag ``json:"licensed,omitempty"``: Licensed reports whether the role is enabled under the active license.
- `UsedByUsers` (`int`) — tag ``json:"usedByUsers,omitempty"``: UsedByUsers is the count of users assigned to this role when withUsageCount is true.
- `UsedByProjects` (`int`) — tag ``json:"usedByProjects,omitempty"``: UsedByProjects is the count of projects using this role when withUsageCount is true.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (r Role) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Role] including any unknown fields preserved in Extra.

```go
func (r *Role) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Role] and preserves unknown fields in Extra.

#### `type RoleMappingRule` (struct)

```go
type RoleMappingRule struct {
	// ID is the unique rule identifier.
	ID string `json:"id,omitempty"`
	// Type is "instance" or "project".
	Type string `json:"type"`
	// Role is the target role slug assigned when Expression matches.
	Role string `json:"role"`
	// Expression is the matching expression evaluated against user claims.
	Expression string `json:"expression"`
	// Order is the evaluation priority index.
	Order int `json:"order,omitempty"`
	// ProjectIDs lists target project IDs when Type is "project".
	ProjectIDs []string `json:"projectIds,omitempty"`
	// CreatedAt is the creation timestamp.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RoleMappingRule maps SSO/LDAP attributes to instance or project roles
(Enterprise).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique rule identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is "instance" or "project".
- `Role` (`string`) — tag ``json:"role"``: Role is the target role slug assigned when Expression matches.
- `Expression` (`string`) — tag ``json:"expression"``: Expression is the matching expression evaluated against user claims.
- `Order` (`int`) — tag ``json:"order,omitempty"``: Order is the evaluation priority index.
- `ProjectIDs` (`[]string`) — tag ``json:"projectIds,omitempty"``: ProjectIDs lists target project IDs when Type is "project".
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (r RoleMappingRule) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [RoleMappingRule] including any unknown fields preserved in Extra.

```go
func (r *RoleMappingRule) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [RoleMappingRule] and preserves unknown fields in Extra.

#### `type RoleMappingRuleListOptions` (struct)

```go
type RoleMappingRuleListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Type filters rules by "instance" or "project".
	Type string
}
```

RoleMappingRuleListOptions configures [RolesService.ListMappingRules].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Type` (`string`): Type filters rules by "instance" or "project".

#### `type RoleMappingRuleMoveRequest` (struct)

```go
type RoleMappingRuleMoveRequest struct {
	// TargetIndex is the zero-based target evaluation index.
	TargetIndex int `json:"targetIndex"`
}
```

RoleMappingRuleMoveRequest holds parameters for [RolesService.MoveMappingRule].

**Campos:**

- `TargetIndex` (`int`) — tag ``json:"targetIndex"``: TargetIndex is the zero-based target evaluation index.

#### `type RoleMappingRuleUpdate` (struct)

```go
type RoleMappingRuleUpdate struct {
	// Role updates the assigned role slug.
	Role string `json:"role,omitempty"`
	// Expression updates the claim matching expression.
	Expression string `json:"expression,omitempty"`
	// ProjectIDs updates the target project IDs.
	ProjectIDs []string `json:"projectIds,omitempty"`
}
```

RoleMappingRuleUpdate holds parameters for [RolesService.UpdateMappingRule].

**Campos:**

- `Role` (`string`) — tag ``json:"role,omitempty"``: Role updates the assigned role slug.
- `Expression` (`string`) — tag ``json:"expression,omitempty"``: Expression updates the claim matching expression.
- `ProjectIDs` (`[]string`) — tag ``json:"projectIds,omitempty"``: ProjectIDs updates the target project IDs.

#### `type RoleUpdate` (struct)

```go
type RoleUpdate struct {
	// DisplayName updates the role display name.
	DisplayName string `json:"displayName,omitempty"`
	// Description updates or clears the role description.
	Description Nullable[string] `json:"description,omitzero"`
	// Scopes replaces the permission scopes granted by the role.
	Scopes []string `json:"scopes,omitempty"`
}
```

RoleUpdate holds parameters for [RolesService.Update].

**Campos:**

- `DisplayName` (`string`) — tag ``json:"displayName,omitempty"``: DisplayName updates the role display name.
- `Description` (`Nullable[string]`) — tag ``json:"description,omitzero"``: Description updates or clears the role description.
- `Scopes` (`[]string`) — tag ``json:"scopes,omitempty"``: Scopes replaces the permission scopes granted by the role.

#### `type RolesListResponse` (struct)

```go
type RolesListResponse struct {
	// Global lists global instance roles.
	Global []Role `json:"global"`
	// Project lists project-scoped roles.
	Project []Role `json:"project"`
}
```

RolesListResponse is returned by [RolesService.List].

**Campos:**

- `Global` (`[]Role`) — tag ``json:"global"``: Global lists global instance roles.
- `Project` (`[]Role`) — tag ``json:"project"``: Project lists project-scoped roles.

#### `type RolesService` (struct)

```go
type RolesService struct {
	// client is the owning SDK client.
	client *Client
}
```

RolesService provides operations on custom roles and role mapping rules.
Requires a paid n8n Enterprise license.

**Métodos:**

```go
func (s *RolesService) Create(ctx context.Context, in Role, opts ...CallOption) (*Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in Role`, `opts ...CallOption`
- **Retornos:** `*Role`, `*Response`, `error`

Create creates a new custom role (Enterprise). Read-only fields and Extra on
in are omitted.

```go
func (s *RolesService) CreateMappingRule(ctx context.Context, in RoleMappingRule, opts ...CallOption) (*RoleMappingRule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RoleMappingRule`, `opts ...CallOption`
- **Retornos:** `*RoleMappingRule`, `*Response`, `error`

CreateMappingRule creates a new role mapping rule (Enterprise). Read-only
fields and Extra on in are omitted.

```go
func (s *RolesService) Delete(ctx context.Context, roleSlug, reassignRoleSlug string, opts ...CallOption) (*Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `roleSlug string`, `reassignRoleSlug string`, `opts ...CallOption`
- **Retornos:** `*Role`, `*Response`, `error`

Delete permanently deletes a custom role by slug, optionally reassigning
affected users to reassignRoleSlug (Enterprise). This operation deletes data
and is never retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *RolesService) DeleteMappingRule(ctx context.Context, ruleID string, opts ...CallOption) (*RoleMappingRule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ruleID string`, `opts ...CallOption`
- **Retornos:** `*RoleMappingRule`, `*Response`, `error`

DeleteMappingRule permanently deletes a role mapping rule by ID (Enterprise).
This operation deletes data and is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *RolesService) Get(ctx context.Context, roleSlug string, withUsageCount *bool) (*Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `roleSlug string`, `withUsageCount *bool`
- **Retornos:** `*Role`, `*Response`, `error`

Get retrieves a role by slug (Enterprise).

```go
func (s *RolesService) List(ctx context.Context, withUsageCount *bool) (*RolesListResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `withUsageCount *bool`
- **Retornos:** `*RolesListResponse`, `*Response`, `error`

List returns all global and project roles (Enterprise).

```go
func (s *RolesService) ListMappingRules(ctx context.Context, opts RoleMappingRuleListOptions) (Page[RoleMappingRule], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts RoleMappingRuleListOptions`
- **Retornos:** `Page[RoleMappingRule]`, `*Response`, `error`

ListMappingRules returns a page of role mapping rules (Enterprise).

```go
func (s *RolesService) MoveMappingRule(ctx context.Context, ruleID string, in RoleMappingRuleMoveRequest, opts ...CallOption) (*RoleMappingRule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ruleID string`, `in RoleMappingRuleMoveRequest`, `opts ...CallOption`
- **Retornos:** `*RoleMappingRule`, `*Response`, `error`

MoveMappingRule reorders a role mapping rule to targetIndex (Enterprise).

```go
func (s *RolesService) Update(ctx context.Context, roleSlug string, in RoleUpdate, opts ...CallOption) (*Role, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `roleSlug string`, `in RoleUpdate`, `opts ...CallOption`
- **Retornos:** `*Role`, `*Response`, `error`

Update updates a custom role by slug (Enterprise).

```go
func (s *RolesService) UpdateMappingRule(ctx context.Context, ruleID string, in RoleMappingRuleUpdate, opts ...CallOption) (*RoleMappingRule, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ruleID string`, `in RoleMappingRuleUpdate`, `opts ...CallOption`
- **Retornos:** `*RoleMappingRule`, `*Response`, `error`

UpdateMappingRule updates a role mapping rule by ID (Enterprise).

#### `type SAMLAttributeMapping` (struct)

```go
type SAMLAttributeMapping struct {
	// Email is the SAML attribute name for email.
	Email string `json:"email,omitempty"`
	// EmailVerified is the SAML attribute name for email verification status.
	EmailVerified string `json:"emailVerified,omitempty"`
	// FirstName is the SAML attribute name for first name.
	FirstName string `json:"firstName,omitempty"`
	// LastName is the SAML attribute name for last name.
	LastName string `json:"lastName,omitempty"`
	// UserPrincipalName is the SAML attribute name for user principal name.
	UserPrincipalName string `json:"userPrincipalName,omitempty"`
	// N8nInstanceRole is the SAML attribute name for instance role mapping.
	N8nInstanceRole string `json:"n8nInstanceRole,omitempty"`
	// N8nProjectRoles lists SAML attribute names for project role mapping.
	N8nProjectRoles []string `json:"n8nProjectRoles,omitempty"`
}
```

SAMLAttributeMapping maps SAML assertion attributes to n8n user fields.

**Campos:**

- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the SAML attribute name for email.
- `EmailVerified` (`string`) — tag ``json:"emailVerified,omitempty"``: EmailVerified is the SAML attribute name for email verification status.
- `FirstName` (`string`) — tag ``json:"firstName,omitempty"``: FirstName is the SAML attribute name for first name.
- `LastName` (`string`) — tag ``json:"lastName,omitempty"``: LastName is the SAML attribute name for last name.
- `UserPrincipalName` (`string`) — tag ``json:"userPrincipalName,omitempty"``: UserPrincipalName is the SAML attribute name for user principal name.
- `N8nInstanceRole` (`string`) — tag ``json:"n8nInstanceRole,omitempty"``: N8nInstanceRole is the SAML attribute name for instance role mapping.
- `N8nProjectRoles` (`[]string`) — tag ``json:"n8nProjectRoles,omitempty"``: N8nProjectRoles lists SAML attribute names for project role mapping.

#### `type SAMLConfiguration` (struct)

```go
type SAMLConfiguration struct {
	// LoginEnabled enables SAML login.
	LoginEnabled bool `json:"loginEnabled"`
	// LoginLabel is the custom label on the SAML login button.
	LoginLabel string `json:"loginLabel,omitempty"`
	// LoginBinding is "redirect" or "post".
	LoginBinding string `json:"loginBinding,omitempty"`
	// ACSBinding is "redirect" or "post".
	ACSBinding string `json:"acsBinding,omitempty"`
	// EntityID is the Service Provider entity ID.
	EntityID string `json:"entityID,omitempty"`
	// ReturnURL is the Assertion Consumer Service URL.
	ReturnURL string `json:"returnUrl,omitempty"`
	// RelayState is the default SAML RelayState value.
	RelayState string `json:"relayState,omitempty"`
	// Metadata holds raw IdP XML metadata.
	Metadata string `json:"metadata,omitempty"`
	// MetadataURL is the URL to fetch IdP XML metadata.
	MetadataURL string `json:"metadataUrl,omitempty"`
	// IgnoreSSL disables TLS certificate verification for metadata fetches.
	IgnoreSSL bool `json:"ignoreSSL,omitempty"`
	// AuthnRequestsSigned signs outgoing SAML AuthnRequests when true.
	AuthnRequestsSigned bool `json:"authnRequestsSigned,omitempty"`
	// WantAssertionsSigned requires signed SAML assertions.
	WantAssertionsSigned bool `json:"wantAssertionsSigned,omitempty"`
	// WantMessageSigned requires signed SAML response messages.
	WantMessageSigned bool `json:"wantMessageSigned,omitempty"`
	// EmailVerifiedRequired requires verified email attributes.
	EmailVerifiedRequired bool `json:"emailVerifiedRequired,omitempty"`
	// SigningCertificate is the X.509 public signing certificate PEM.
	SigningCertificate string `json:"signingCertificate,omitempty"`
	// SigningPrivateKey is the private signing key PEM stored as [Secret].
	SigningPrivateKey Secret `json:"signingPrivateKey,omitzero"`
	// Mapping maps SAML attributes to n8n user fields.
	Mapping *SAMLAttributeMapping `json:"mapping,omitempty"`
	// SignatureConfig configures XML signature placement.
	SignatureConfig *SAMLSignatureConfig `json:"signatureConfig,omitempty"`
}
```

SAMLConfiguration holds SAML 2.0 SSO settings (Enterprise).
SigningPrivateKey uses [Secret] so it is never logged or leaked in errors.

**Campos:**

- `LoginEnabled` (`bool`) — tag ``json:"loginEnabled"``: LoginEnabled enables SAML login.
- `LoginLabel` (`string`) — tag ``json:"loginLabel,omitempty"``: LoginLabel is the custom label on the SAML login button.
- `LoginBinding` (`string`) — tag ``json:"loginBinding,omitempty"``: LoginBinding is "redirect" or "post".
- `ACSBinding` (`string`) — tag ``json:"acsBinding,omitempty"``: ACSBinding is "redirect" or "post".
- `EntityID` (`string`) — tag ``json:"entityID,omitempty"``: EntityID is the Service Provider entity ID.
- `ReturnURL` (`string`) — tag ``json:"returnUrl,omitempty"``: ReturnURL is the Assertion Consumer Service URL.
- `RelayState` (`string`) — tag ``json:"relayState,omitempty"``: RelayState is the default SAML RelayState value.
- `Metadata` (`string`) — tag ``json:"metadata,omitempty"``: Metadata holds raw IdP XML metadata.
- `MetadataURL` (`string`) — tag ``json:"metadataUrl,omitempty"``: MetadataURL is the URL to fetch IdP XML metadata.
- `IgnoreSSL` (`bool`) — tag ``json:"ignoreSSL,omitempty"``: IgnoreSSL disables TLS certificate verification for metadata fetches.
- `AuthnRequestsSigned` (`bool`) — tag ``json:"authnRequestsSigned,omitempty"``: AuthnRequestsSigned signs outgoing SAML AuthnRequests when true.
- `WantAssertionsSigned` (`bool`) — tag ``json:"wantAssertionsSigned,omitempty"``: WantAssertionsSigned requires signed SAML assertions.
- `WantMessageSigned` (`bool`) — tag ``json:"wantMessageSigned,omitempty"``: WantMessageSigned requires signed SAML response messages.
- `EmailVerifiedRequired` (`bool`) — tag ``json:"emailVerifiedRequired,omitempty"``: EmailVerifiedRequired requires verified email attributes.
- `SigningCertificate` (`string`) — tag ``json:"signingCertificate,omitempty"``: SigningCertificate is the X.509 public signing certificate PEM.
- `SigningPrivateKey` (`Secret`) — tag ``json:"signingPrivateKey,omitzero"``: SigningPrivateKey is the private signing key PEM stored as [Secret].
- `Mapping` (`*SAMLAttributeMapping`) — tag ``json:"mapping,omitempty"``: Mapping maps SAML attributes to n8n user fields.
- `SignatureConfig` (`*SAMLSignatureConfig`) — tag ``json:"signatureConfig,omitempty"``: SignatureConfig configures XML signature placement.

#### `type SAMLSignatureConfig` (struct)

```go
type SAMLSignatureConfig struct {
	// Prefix is the XML namespace prefix for signatures.
	Prefix string `json:"prefix,omitempty"`
	// Location configures where the XML signature is inserted.
	Location *SAMLSignatureLocation `json:"location,omitempty"`
}
```

SAMLSignatureConfig configures XML digital signatures for SAML requests.

**Campos:**

- `Prefix` (`string`) — tag ``json:"prefix,omitempty"``: Prefix is the XML namespace prefix for signatures.
- `Location` (`*SAMLSignatureLocation`) — tag ``json:"location,omitempty"``: Location configures where the XML signature is inserted.

#### `type SAMLSignatureLocation` (struct)

```go
type SAMLSignatureLocation struct {
	// Action is "before", "after", "prepend", or "append".
	Action string `json:"action,omitempty"`
	// Reference is the XPath reference expression.
	Reference string `json:"reference,omitempty"`
}
```

SAMLSignatureLocation configures XML signature placement in SAML requests.

**Campos:**

- `Action` (`string`) — tag ``json:"action,omitempty"``: Action is "before", "after", "prepend", or "append".
- `Reference` (`string`) — tag ``json:"reference,omitempty"``: Reference is the XPath reference expression.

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

#### `type SecurityPolicy` (struct)

```go
type SecurityPolicy struct {
	// PersonalSpacePublishing allows publishing workflows in personal spaces.
	PersonalSpacePublishing bool `json:"personalSpacePublishing"`
	// PersonalSpaceSharing allows sharing resources from personal spaces.
	PersonalSpaceSharing bool `json:"personalSpaceSharing"`
	// PublishedPersonalWorkflowsCount reports currently published personal workflows.
	PublishedPersonalWorkflowsCount int `json:"publishedPersonalWorkflowsCount,omitempty"`
	// SharedPersonalCredentialsCount reports currently shared personal credentials.
	SharedPersonalCredentialsCount int `json:"sharedPersonalCredentialsCount,omitempty"`
	// SharedPersonalWorkflowsCount reports currently shared personal workflows.
	SharedPersonalWorkflowsCount int `json:"sharedPersonalWorkflowsCount,omitempty"`
	// RedactionEnforcement sets the minimum execution data redaction policy.
	RedactionEnforcement *RedactionEnforcement `json:"redactionEnforcement,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SecurityPolicy configures instance-wide personal space and redaction rules
(Enterprise).

**Campos:**

- `PersonalSpacePublishing` (`bool`) — tag ``json:"personalSpacePublishing"``: PersonalSpacePublishing allows publishing workflows in personal spaces.
- `PersonalSpaceSharing` (`bool`) — tag ``json:"personalSpaceSharing"``: PersonalSpaceSharing allows sharing resources from personal spaces.
- `PublishedPersonalWorkflowsCount` (`int`) — tag ``json:"publishedPersonalWorkflowsCount,omitempty"``: PublishedPersonalWorkflowsCount reports currently published personal workflows.
- `SharedPersonalCredentialsCount` (`int`) — tag ``json:"sharedPersonalCredentialsCount,omitempty"``: SharedPersonalCredentialsCount reports currently shared personal credentials.
- `SharedPersonalWorkflowsCount` (`int`) — tag ``json:"sharedPersonalWorkflowsCount,omitempty"``: SharedPersonalWorkflowsCount reports currently shared personal workflows.
- `RedactionEnforcement` (`*RedactionEnforcement`) — tag ``json:"redactionEnforcement,omitempty"``: RedactionEnforcement sets the minimum execution data redaction policy.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (p SecurityPolicy) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [SecurityPolicy] including any unknown fields preserved in Extra.

```go
func (p *SecurityPolicy) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [SecurityPolicy] and preserves unknown fields in Extra.

#### `type SettingsService` (struct)

```go
type SettingsService struct {
	// client is the owning SDK client.
	client *Client
}
```

SettingsService provides operations on instance settings: Public API rate
limits, security policy, LDAP, OpenTelemetry, SSO (OIDC and SAML), and log
streaming. Most settings endpoints require a paid n8n Enterprise license.

**Métodos:**

```go
func (s *SettingsService) CreateLogStreamingDestination(ctx context.Context, in LogStreamingDestination, opts ...CallOption) (*LogStreamingDestination, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LogStreamingDestination`, `opts ...CallOption`
- **Retornos:** `*LogStreamingDestination`, `*Response`, `error`

CreateLogStreamingDestination creates a new log streaming destination (Enterprise).

```go
func (s *SettingsService) DeleteLogStreamingDestination(ctx context.Context, destinationID string, opts ...CallOption) (*LogStreamingDestination, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `destinationID string`, `opts ...CallOption`
- **Retornos:** `*LogStreamingDestination`, `*Response`, `error`

DeleteLogStreamingDestination permanently deletes a log streaming destination (Enterprise).
This operation deletes configuration and is never retried automatically
unless [WithIdempotencyKey] is supplied.

```go
func (s *SettingsService) GetLDAP(ctx context.Context) (*LDAPConfiguration, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*LDAPConfiguration`, `*Response`, `error`

GetLDAP retrieves the LDAP configuration (Enterprise).

```go
func (s *SettingsService) GetLogStreamingDestination(ctx context.Context, destinationID string) (*LogStreamingDestination, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `destinationID string`
- **Retornos:** `*LogStreamingDestination`, `*Response`, `error`

GetLogStreamingDestination retrieves a log streaming destination by ID (Enterprise).

```go
func (s *SettingsService) GetOIDC(ctx context.Context) (*OIDCConfiguration, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*OIDCConfiguration`, `*Response`, `error`

GetOIDC retrieves OpenID Connect SSO configuration (Enterprise).

```go
func (s *SettingsService) GetOTel(ctx context.Context) (*OTelSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*OTelSettings`, `*Response`, `error`

GetOTel retrieves OpenTelemetry settings (Enterprise).

```go
func (s *SettingsService) GetRateLimits(ctx context.Context) (*RateLimitSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*RateLimitSettings`, `*Response`, `error`

GetRateLimits retrieves Public API rate limit settings.

```go
func (s *SettingsService) GetSAML(ctx context.Context) (*SAMLConfiguration, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*SAMLConfiguration`, `*Response`, `error`

GetSAML retrieves SAML 2.0 SSO configuration (Enterprise).

```go
func (s *SettingsService) GetSecurityPolicy(ctx context.Context) (*SecurityPolicy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*SecurityPolicy`, `*Response`, `error`

GetSecurityPolicy retrieves the instance security policy (Enterprise).

```go
func (s *SettingsService) ListLDAPSyncRuns(ctx context.Context, opts ListOptions) (Page[LDAPSyncRun], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[LDAPSyncRun]`, `*Response`, `error`

ListLDAPSyncRuns returns a page of historical LDAP synchronization runs (Enterprise).

```go
func (s *SettingsService) ListLogStreamingDestinations(ctx context.Context) (*LogStreamingDestinationsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*LogStreamingDestinationsResponse`, `*Response`, `error`

ListLogStreamingDestinations returns all configured log streaming destinations (Enterprise).

```go
func (s *SettingsService) ListLogStreamingEventTypes(ctx context.Context) (*LogStreamingEventTypesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*LogStreamingEventTypesResponse`, `*Response`, `error`

ListLogStreamingEventTypes returns all event types available for log streaming (Enterprise).

```go
func (s *SettingsService) RunLDAPSync(ctx context.Context, in LDAPSyncRequest, opts ...CallOption) (*LDAPSyncRun, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LDAPSyncRequest`, `opts ...CallOption`
- **Retornos:** `*LDAPSyncRun`, `*Response`, `error`

RunLDAPSync triggers a dry or live LDAP user synchronization (Enterprise).
Because a live sync creates, updates, and disables users, it is never retried
automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *SettingsService) TestLogStreamingDestination(ctx context.Context, destinationID string, opts ...CallOption) (*LogStreamingTestResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `destinationID string`, `opts ...CallOption`
- **Retornos:** `*LogStreamingTestResult`, `*Response`, `error`

TestLogStreamingDestination sends a test event to a log streaming destination (Enterprise).

```go
func (s *SettingsService) TestOTelTrace(ctx context.Context, in OTelTestTraceRequest, opts ...CallOption) (*OTelTestTraceResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in OTelTestTraceRequest`, `opts ...CallOption`
- **Retornos:** `*OTelTestTraceResult`, `*Response`, `error`

TestOTelTrace sends a test trace to verify OTLP collector connectivity (Enterprise).

```go
func (s *SettingsService) UpdateLDAP(ctx context.Context, in LDAPConfiguration, opts ...CallOption) (*LDAPConfiguration, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in LDAPConfiguration`, `opts ...CallOption`
- **Retornos:** `*LDAPConfiguration`, `*Response`, `error`

UpdateLDAP updates the LDAP configuration (Enterprise).

```go
func (s *SettingsService) UpdateLogStreamingDestination(ctx context.Context, destinationID string, in LogStreamingDestination, opts ...CallOption) (*LogStreamingDestination, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `destinationID string`, `in LogStreamingDestination`, `opts ...CallOption`
- **Retornos:** `*LogStreamingDestination`, `*Response`, `error`

UpdateLogStreamingDestination updates a log streaming destination by ID (Enterprise).

```go
func (s *SettingsService) UpdateOIDC(ctx context.Context, in OIDCConfiguration, opts ...CallOption) (*OIDCConfiguration, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in OIDCConfiguration`, `opts ...CallOption`
- **Retornos:** `*OIDCConfiguration`, `*Response`, `error`

UpdateOIDC updates OpenID Connect SSO configuration (Enterprise).

```go
func (s *SettingsService) UpdateOTel(ctx context.Context, in OTelSettings, opts ...CallOption) (*OTelSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in OTelSettings`, `opts ...CallOption`
- **Retornos:** `*OTelSettings`, `*Response`, `error`

UpdateOTel updates OpenTelemetry settings (Enterprise).

```go
func (s *SettingsService) UpdateRateLimits(ctx context.Context, in RateLimitSettings, opts ...CallOption) (*RateLimitSettings, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in RateLimitSettings`, `opts ...CallOption`
- **Retornos:** `*RateLimitSettings`, `*Response`, `error`

UpdateRateLimits updates Public API rate limit settings. Read-only
EnvManagedFields and Extra on in are omitted.

```go
func (s *SettingsService) UpdateSAML(ctx context.Context, in SAMLConfiguration, opts ...CallOption) (*SAMLConfiguration, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SAMLConfiguration`, `opts ...CallOption`
- **Retornos:** `*SAMLConfiguration`, `*Response`, `error`

UpdateSAML updates SAML 2.0 SSO configuration (Enterprise).

```go
func (s *SettingsService) UpdateSecurityPolicy(ctx context.Context, in SecurityPolicy, opts ...CallOption) (*SecurityPolicy, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SecurityPolicy`, `opts ...CallOption`
- **Retornos:** `*SecurityPolicy`, `*Response`, `error`

UpdateSecurityPolicy updates the instance security policy (Enterprise).
Unknown root fields in Extra on in are omitted because the schema forbids
additional properties.

#### `type SharedCredential` (struct)

```go
type SharedCredential struct {
	// Role is the sharing role granted to the project.
	Role string `json:"role,omitempty"`
	// CredentialsID is the shared credential identifier.
	CredentialsID string `json:"credentialsId,omitempty"`
	// ProjectID is the project identifier.
	ProjectID string `json:"projectId,omitempty"`
	// Project holds embedded project metadata when returned by the server.
	Project *ProjectSummary `json:"project,omitempty"`
	// CreatedAt is the timestamp when the sharing record was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the sharing record was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}
```

SharedCredential describes a credential sharing binding with a project.

**Campos:**

- `Role` (`string`) — tag ``json:"role,omitempty"``: Role is the sharing role granted to the project.
- `CredentialsID` (`string`) — tag ``json:"credentialsId,omitempty"``: CredentialsID is the shared credential identifier.
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID is the project identifier.
- `Project` (`*ProjectSummary`) — tag ``json:"project,omitempty"``: Project holds embedded project metadata when returned by the server.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the sharing record was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the sharing record was last updated.

#### `type SharedWorkflow` (struct)

```go
type SharedWorkflow struct {
	// Role is the sharing role granted to the project.
	Role string `json:"role"`
	// WorkflowID is the shared workflow identifier.
	WorkflowID string `json:"workflowId"`
	// ProjectID is the project identifier.
	ProjectID string `json:"projectId"`
	// Project holds embedded project metadata when returned by the server.
	Project *ProjectSummary `json:"project,omitempty"`
	// CreatedAt is the timestamp when the sharing record was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the sharing record was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}
```

SharedWorkflow describes a workflow sharing binding with a project.

**Campos:**

- `Role` (`string`) — tag ``json:"role"``: Role is the sharing role granted to the project.
- `WorkflowID` (`string`) — tag ``json:"workflowId"``: WorkflowID is the shared workflow identifier.
- `ProjectID` (`string`) — tag ``json:"projectId"``: ProjectID is the project identifier.
- `Project` (`*ProjectSummary`) — tag ``json:"project,omitempty"``: Project holds embedded project metadata when returned by the server.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the sharing record was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the sharing record was last updated.

#### `type Skill` (struct)

```go
type Skill struct {
	// ID is the unique skill identifier.
	ID string `json:"id,omitempty"`
	// Name is the skill display name.
	Name string `json:"name"`
	// Description explains what the skill does.
	Description string `json:"description"`
	// Instructions holds the skill instructions text.
	Instructions string `json:"instructions,omitempty"`
	// Scope is the visibility scope ("project" or "instance").
	Scope string `json:"scope,omitempty"`
	// ProjectID is the owning project identifier when Scope is "project".
	ProjectID Nullable[string] `json:"projectId,omitzero"`
	// Source indicates how the skill was created ("ui", "agent", "mcp", "assistant", "import", "github", "api").
	Source string `json:"source,omitempty"`
	// AvailableToAssistant exposes the skill to the n8n assistant when true.
	AvailableToAssistant bool `json:"availableToAssistant,omitempty"`
	// AvailableToMCP exposes the skill via MCP when true.
	AvailableToMCP bool `json:"availableToMCP,omitempty"`
	// LatestVersion is the latest sequential version number.
	LatestVersion int `json:"latestVersion,omitempty"`
	// SkillHash is the content hash of the skill.
	SkillHash string `json:"skillHash,omitempty"`
	// References holds optional reference files attached to the skill.
	References []SkillReference `json:"references,omitempty"`
	// CreatedAt is the creation timestamp string.
	CreatedAt string `json:"createdAt,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Skill represents an n8n Skill (v3+).

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique skill identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the skill display name.
- `Description` (`string`) — tag ``json:"description"``: Description explains what the skill does.
- `Instructions` (`string`) — tag ``json:"instructions,omitempty"``: Instructions holds the skill instructions text.
- `Scope` (`string`) — tag ``json:"scope,omitempty"``: Scope is the visibility scope ("project" or "instance").
- `ProjectID` (`Nullable[string]`) — tag ``json:"projectId,omitzero"``: ProjectID is the owning project identifier when Scope is "project".
- `Source` (`string`) — tag ``json:"source,omitempty"``: Source indicates how the skill was created ("ui", "agent", "mcp", "assistant", "import", "github", "api").
- `AvailableToAssistant` (`bool`) — tag ``json:"availableToAssistant,omitempty"``: AvailableToAssistant exposes the skill to the n8n assistant when true.
- `AvailableToMCP` (`bool`) — tag ``json:"availableToMCP,omitempty"``: AvailableToMCP exposes the skill via MCP when true.
- `LatestVersion` (`int`) — tag ``json:"latestVersion,omitempty"``: LatestVersion is the latest sequential version number.
- `SkillHash` (`string`) — tag ``json:"skillHash,omitempty"``: SkillHash is the content hash of the skill.
- `References` (`[]SkillReference`) — tag ``json:"references,omitempty"``: References holds optional reference files attached to the skill.
- `CreatedAt` (`string`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the creation timestamp string.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp string.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (s Skill) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Skill] including any unknown fields preserved in Extra.

```go
func (s *Skill) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Skill] and preserves unknown fields in Extra.

#### `type SkillListOptions` (struct)

```go
type SkillListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// ProjectID filters skills belonging to a specific project.
	ProjectID string
}
```

SkillListOptions configures [SkillsService.List] and [SkillsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `ProjectID` (`string`): ProjectID filters skills belonging to a specific project.

#### `type SkillReference` (struct)

```go
type SkillReference struct {
	// Path is the relative file path of the reference.
	Path string `json:"path"`
	// Content is the file content (plain text or base64 when IsBinary is true).
	Content string `json:"content"`
	// IsBinary indicates whether Content is binary data.
	IsBinary bool `json:"isBinary,omitempty"`
}
```

SkillReference represents a reference file attached to a [Skill].

**Campos:**

- `Path` (`string`) — tag ``json:"path"``: Path is the relative file path of the reference.
- `Content` (`string`) — tag ``json:"content"``: Content is the file content (plain text or base64 when IsBinary is true).
- `IsBinary` (`bool`) — tag ``json:"isBinary,omitempty"``: IsBinary indicates whether Content is binary data.

#### `type SkillSnapshotImportSummary` (struct)

```go
type SkillSnapshotImportSummary struct {
	// CopyPolicy describes how snapshots were copied ("independent-unsynced").
	CopyPolicy string `json:"copyPolicy"`
	// CurrentVersionID is the active local skill version UUID.
	CurrentVersionID string `json:"currentVersionId"`
	// AddedVersionIDs lists newly added local version UUIDs.
	AddedVersionIDs []string `json:"addedVersionIds,omitempty"`
	// PreservationVersionID is the preserved version UUID, if any.
	PreservationVersionID string `json:"preservationVersionId,omitempty"`
	// Mappings maps origin version IDs to local version IDs.
	Mappings []SkillSnapshotMapping `json:"mappings,omitempty"`
}
```

SkillSnapshotImportSummary summarizes imported skill version snapshots.

**Campos:**

- `CopyPolicy` (`string`) — tag ``json:"copyPolicy"``: CopyPolicy describes how snapshots were copied ("independent-unsynced").
- `CurrentVersionID` (`string`) — tag ``json:"currentVersionId"``: CurrentVersionID is the active local skill version UUID.
- `AddedVersionIDs` (`[]string`) — tag ``json:"addedVersionIds,omitempty"``: AddedVersionIDs lists newly added local version UUIDs.
- `PreservationVersionID` (`string`) — tag ``json:"preservationVersionId,omitempty"``: PreservationVersionID is the preserved version UUID, if any.
- `Mappings` (`[]SkillSnapshotMapping`) — tag ``json:"mappings,omitempty"``: Mappings maps origin version IDs to local version IDs.

#### `type SkillSnapshotMapping` (struct)

```go
type SkillSnapshotMapping struct {
	// OriginVersionID is the source skill version UUID.
	OriginVersionID string `json:"originVersionId"`
	// VersionID is the local skill version UUID.
	VersionID string `json:"versionId"`
	// Version is the sequential version number.
	Version int `json:"version"`
}
```

SkillSnapshotMapping maps an origin skill version to its imported version.

**Campos:**

- `OriginVersionID` (`string`) — tag ``json:"originVersionId"``: OriginVersionID is the source skill version UUID.
- `VersionID` (`string`) — tag ``json:"versionId"``: VersionID is the local skill version UUID.
- `Version` (`int`) — tag ``json:"version"``: Version is the sequential version number.

#### `type SkillsService` (struct)

```go
type SkillsService struct {
	// client is the owning SDK client.
	client *Client
}
```

SkillsService provides CRUD operations on n8n Skills. Available in n8n v3+.

**Métodos:**

```go
func (s *SkillsService) All(ctx context.Context, opts SkillListOptions) iter.Seq2[Skill, error]
```

- **Parâmetros:** `ctx context.Context`, `opts SkillListOptions`
- **Retornos:** `iter.Seq2[Skill, error]`

All returns an iterator over all skills matching opts (n8n v3+).

```go
func (s *SkillsService) Create(ctx context.Context, in Skill, opts ...CallOption) (*Skill, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in Skill`, `opts ...CallOption`
- **Retornos:** `*Skill`, `*Response`, `error`

Create creates a new skill (n8n v3+). Read-only fields and Extra on in are omitted.

```go
func (s *SkillsService) Delete(ctx context.Context, skillID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `skillID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a skill by ID (n8n v3+). This operation deletes
data and is never retried automatically unless [WithIdempotencyKey] is
supplied.

```go
func (s *SkillsService) Get(ctx context.Context, skillID string) (*Skill, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `skillID string`
- **Retornos:** `*Skill`, `*Response`, `error`

Get retrieves a skill by ID (n8n v3+).

```go
func (s *SkillsService) List(ctx context.Context, opts SkillListOptions) (Page[Skill], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts SkillListOptions`
- **Retornos:** `Page[Skill]`, `*Response`, `error`

List returns a single page of skills (n8n v3+).

```go
func (s *SkillsService) Update(ctx context.Context, skillID string, in Skill, opts ...CallOption) (*Skill, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `skillID string`, `in Skill`, `opts ...CallOption`
- **Retornos:** `*Skill`, `*Response`, `error`

Update replaces an existing skill by ID (n8n v3+). Root Extra fields on in
are omitted because the OpenAPI write schema forbids additional properties.

#### `type SourceControlFileStatus` (struct)

```go
type SourceControlFileStatus struct {
	// ID is the resource identifier.
	ID string `json:"id"`
	// Name is the resource display name.
	Name string `json:"name"`
	// File is the repository file path.
	File string `json:"file"`
	// Type is the resource kind.
	Type string `json:"type"`
	// Status is the Git change status ("new", "modified", "deleted", etc.).
	Status string `json:"status"`
	// Location indicates whether the change is "local" or "remote".
	Location string `json:"location"`
	// Conflict reports whether a merge conflict exists.
	Conflict bool `json:"conflict"`
	// Pushed reports whether the file was pushed.
	Pushed bool `json:"pushed,omitempty"`
	// IsLocalPublished reports whether the local workflow is published.
	IsLocalPublished bool `json:"isLocalPublished,omitempty"`
	// IsRemoteArchived reports whether the remote workflow is archived.
	IsRemoteArchived bool `json:"isRemoteArchived,omitempty"`
	// Owner identifies the owning project.
	Owner *SourceControlOwner `json:"owner,omitempty"`
	// ParentFolderID is the parent folder identifier, if any.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// FolderPath lists the local folder path segments.
	FolderPath []string `json:"folderPath,omitempty"`
	// RemoteFolderPath lists the remote folder path segments.
	RemoteFolderPath []string `json:"remoteFolderPath,omitempty"`
	// TransferTo is the destination project ID if a transfer is pending.
	TransferTo string `json:"transferTo,omitempty"`
	// PublishingError holds a publishing error message, if any.
	PublishingError string `json:"publishingError,omitempty"`
	// PublishingErrorDetails holds structured publishing error details.
	PublishingErrorDetails *SourceControlPublishingErrorDetails `json:"publishingErrorDetails,omitempty"`
	// ContentImportPolicy holds policy check results, if any.
	ContentImportPolicy *ContentImportPolicyResult `json:"contentImportPolicy,omitempty"`
	// UpdatedAt is the last update timestamp string.
	UpdatedAt string `json:"updatedAt,omitempty"`
}
```

SourceControlFileStatus represents a single changed file returned by source
control status, pull, or push operations.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the resource identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the resource display name.
- `File` (`string`) — tag ``json:"file"``: File is the repository file path.
- `Type` (`string`) — tag ``json:"type"``: Type is the resource kind.
- `Status` (`string`) — tag ``json:"status"``: Status is the Git change status ("new", "modified", "deleted", etc.).
- `Location` (`string`) — tag ``json:"location"``: Location indicates whether the change is "local" or "remote".
- `Conflict` (`bool`) — tag ``json:"conflict"``: Conflict reports whether a merge conflict exists.
- `Pushed` (`bool`) — tag ``json:"pushed,omitempty"``: Pushed reports whether the file was pushed.
- `IsLocalPublished` (`bool`) — tag ``json:"isLocalPublished,omitempty"``: IsLocalPublished reports whether the local workflow is published.
- `IsRemoteArchived` (`bool`) — tag ``json:"isRemoteArchived,omitempty"``: IsRemoteArchived reports whether the remote workflow is archived.
- `Owner` (`*SourceControlOwner`) — tag ``json:"owner,omitempty"``: Owner identifies the owning project.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID is the parent folder identifier, if any.
- `FolderPath` (`[]string`) — tag ``json:"folderPath,omitempty"``: FolderPath lists the local folder path segments.
- `RemoteFolderPath` (`[]string`) — tag ``json:"remoteFolderPath,omitempty"``: RemoteFolderPath lists the remote folder path segments.
- `TransferTo` (`string`) — tag ``json:"transferTo,omitempty"``: TransferTo is the destination project ID if a transfer is pending.
- `PublishingError` (`string`) — tag ``json:"publishingError,omitempty"``: PublishingError holds a publishing error message, if any.
- `PublishingErrorDetails` (`*SourceControlPublishingErrorDetails`) — tag ``json:"publishingErrorDetails,omitempty"``: PublishingErrorDetails holds structured publishing error details.
- `ContentImportPolicy` (`*ContentImportPolicyResult`) — tag ``json:"contentImportPolicy,omitempty"``: ContentImportPolicy holds policy check results, if any.
- `UpdatedAt` (`string`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the last update timestamp string.

#### `type SourceControlOwner` (struct)

```go
type SourceControlOwner struct {
	// ProjectID is the owning project identifier.
	ProjectID string `json:"projectId"`
	// ProjectName is the owning project display name.
	ProjectName string `json:"projectName"`
	// Type is the project kind ("personal" or "team").
	Type string `json:"type"`
}
```

SourceControlOwner identifies the project owning a source control entry.

**Campos:**

- `ProjectID` (`string`) — tag ``json:"projectId"``: ProjectID is the owning project identifier.
- `ProjectName` (`string`) — tag ``json:"projectName"``: ProjectName is the owning project display name.
- `Type` (`string`) — tag ``json:"type"``: Type is the project kind ("personal" or "team").

#### `type SourceControlPublishingErrorDetails` (struct)

```go
type SourceControlPublishingErrorDetails struct {
	// Reason is the failure reason (for example, "review_pending", "insufficient_permissions").
	Reason string `json:"reason"`
	// VersionID is the workflow version identifier, if any.
	VersionID string `json:"versionId,omitempty"`
	// WorkflowReviewRequestID is the review request identifier, if any.
	WorkflowReviewRequestID string `json:"workflowReviewRequestId,omitempty"`
}
```

SourceControlPublishingErrorDetails describes why automatic publishing
failed during a source control operation.

**Campos:**

- `Reason` (`string`) — tag ``json:"reason"``: Reason is the failure reason (for example, "review_pending", "insufficient_permissions").
- `VersionID` (`string`) — tag ``json:"versionId,omitempty"``: VersionID is the workflow version identifier, if any.
- `WorkflowReviewRequestID` (`string`) — tag ``json:"workflowReviewRequestId,omitempty"``: WorkflowReviewRequestID is the review request identifier, if any.

#### `type SourceControlPullRequest` (struct)

```go
type SourceControlPullRequest struct {
	// Force overwrites local changes when true.
	Force *bool `json:"force,omitempty"`
	// AutoPublish controls automatic workflow publishing after pull
	// ("none", "all", or "published").
	AutoPublish string `json:"autoPublish,omitempty"`
}
```

SourceControlPullRequest holds parameters for [SourceControlService.Pull].

**Campos:**

- `Force` (`*bool`) — tag ``json:"force,omitempty"``: Force overwrites local changes when true.
- `AutoPublish` (`string`) — tag ``json:"autoPublish,omitempty"``: AutoPublish controls automatic workflow publishing after pull

#### `type SourceControlPushFile` (struct)

```go
type SourceControlPushFile struct {
	// ID is the resource identifier.
	ID string `json:"id"`
	// Type is the resource kind ("credential", "workflow", "tags", "variables",
	// "file", "folders", "project", "datatable").
	Type string `json:"type"`
}
```

SourceControlPushFile identifies a single file to push in
[SourceControlPushRequest].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the resource identifier.
- `Type` (`string`) — tag ``json:"type"``: Type is the resource kind ("credential", "workflow", "tags", "variables",

#### `type SourceControlPushRequest` (struct)

```go
type SourceControlPushRequest struct {
	// CommitMessage is the Git commit message for the push.
	CommitMessage string `json:"commitMessage"`
	// FileNames lists the resources to include in the push.
	FileNames []SourceControlPushFile `json:"fileNames"`
	// Force forces the push when true.
	Force *bool `json:"force,omitempty"`
}
```

SourceControlPushRequest holds parameters for [SourceControlService.Push].

**Campos:**

- `CommitMessage` (`string`) — tag ``json:"commitMessage"``: CommitMessage is the Git commit message for the push.
- `FileNames` (`[]SourceControlPushFile`) — tag ``json:"fileNames"``: FileNames lists the resources to include in the push.
- `Force` (`*bool`) — tag ``json:"force,omitempty"``: Force forces the push when true.

#### `type SourceControlService` (struct)

```go
type SourceControlService struct {
	// client is the owning SDK client.
	client *Client
}
```

SourceControlService provides Git source control status, pull, and push
operations. Requires a paid n8n Enterprise license.

**Métodos:**

```go
func (s *SourceControlService) Pull(ctx context.Context, in *SourceControlPullRequest, opts ...CallOption) ([]SourceControlFileStatus, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in *SourceControlPullRequest`, `opts ...CallOption`
- **Retornos:** `[]SourceControlFileStatus`, `*Response`, `error`

Pull pulls changes from the configured Git repository into the n8n instance.
Requires a paid n8n Enterprise license. Because pull may overwrite local
workflows and publish triggers, it is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *SourceControlService) Push(ctx context.Context, in SourceControlPushRequest, opts ...CallOption) (*SourceControlStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in SourceControlPushRequest`, `opts ...CallOption`
- **Retornos:** `*SourceControlStatusResponse`, `*Response`, `error`

Push commits and pushes local changes to the configured Git repository.
Requires a paid n8n Enterprise license.

```go
func (s *SourceControlService) Status(ctx context.Context, direction string) (*SourceControlStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `direction string`
- **Retornos:** `*SourceControlStatusResponse`, `*Response`, `error`

Status returns pending source control changes for direction ("push" or
"pull"). Requires a paid n8n Enterprise license.

#### `type SourceControlStatusResponse` (struct)

```go
type SourceControlStatusResponse struct {
	// Data holds the list of file status entries.
	Data []SourceControlFileStatus `json:"data"`
}
```

SourceControlStatusResponse wraps the list of file statuses returned by
[SourceControlService.Status] and [SourceControlService.Push].

**Campos:**

- `Data` (`[]SourceControlFileStatus`) — tag ``json:"data"``: Data holds the list of file status entries.

#### `type Tag` (struct)

```go
type Tag struct {
	// ID is the unique tag identifier.
	ID string `json:"id,omitempty"`
	// Name is the tag display name.
	Name string `json:"name"`
	// CreatedAt is the timestamp when the tag was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the tag was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Tag represents an n8n tag used to organize workflows and executions.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique tag identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the tag display name.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the tag was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the tag was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (t Tag) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Tag] including any unknown fields preserved in Extra.

```go
func (t *Tag) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Tag] and preserves unknown fields in Extra.

#### `type TagRef` (struct)

```go
type TagRef struct {
	// ID is the unique tag identifier.
	ID string `json:"id"`
}
```

TagRef references an existing tag by ID when updating workflow or execution
tags.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique tag identifier.

#### `type TagsService` (struct)

```go
type TagsService struct {
	// client is the owning SDK client.
	client *Client
}
```

TagsService provides CRUD operations on n8n tags.

**Métodos:**

```go
func (s *TagsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Tag, error]
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `iter.Seq2[Tag, error]`

All returns an iterator over all tags.

```go
func (s *TagsService) Create(ctx context.Context, in Tag, opts ...CallOption) (*Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in Tag`, `opts ...CallOption`
- **Retornos:** `*Tag`, `*Response`, `error`

Create creates a new tag. Read-only fields and Extra on in are omitted.

```go
func (s *TagsService) Delete(ctx context.Context, tagID string, opts ...CallOption) (*Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `tagID string`, `opts ...CallOption`
- **Retornos:** `*Tag`, `*Response`, `error`

Delete permanently deletes a tag. This operation deletes data and is never
retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *TagsService) Get(ctx context.Context, tagID string) (*Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `tagID string`
- **Retornos:** `*Tag`, `*Response`, `error`

Get retrieves a tag by ID.

```go
func (s *TagsService) List(ctx context.Context, opts ListOptions) (Page[Tag], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `Page[Tag]`, `*Response`, `error`

List returns a single page of tags.

```go
func (s *TagsService) Update(ctx context.Context, tagID string, in Tag, opts ...CallOption) (*Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `tagID string`, `in Tag`, `opts ...CallOption`
- **Retornos:** `*Tag`, `*Response`, `error`

Update renames an existing tag. Read-only fields and Extra on in are omitted.

#### `type TelemetryTag` (struct)

```go
type TelemetryTag struct {
	// Key is the telemetry tag key.
	Key string `json:"key"`
	// Value is the telemetry tag value.
	Value string `json:"value"`
}
```

TelemetryTag represents a key-value custom telemetry tag attached to a
workflow or project.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key is the telemetry tag key.
- `Value` (`string`) — tag ``json:"value"``: Value is the telemetry tag value.

#### `type TransferRequest` (struct)

```go
type TransferRequest struct {
	// DestinationProjectID is the target project identifier.
	DestinationProjectID string `json:"destinationProjectId"`
}
```

TransferRequest specifies the destination project for transferring a
workflow or credential (Enterprise).

**Campos:**

- `DestinationProjectID` (`string`) — tag ``json:"destinationProjectId"``: DestinationProjectID is the target project identifier.

#### `type User` (struct)

```go
type User struct {
	// ID is the unique user identifier.
	ID string `json:"id"`
	// Email is the user email address.
	Email string `json:"email,omitempty"`
	// FirstName is the user's first name.
	FirstName string `json:"firstName,omitempty"`
	// LastName is the user's last name.
	LastName string `json:"lastName,omitempty"`
	// IsPending reports whether the user has not yet accepted their invite.
	IsPending bool `json:"isPending,omitempty"`
	// MFAEnabled reports whether multi-factor authentication is active.
	MFAEnabled bool `json:"mfaEnabled,omitempty"`
	// Role is the user's global role slug (for example, "global:admin").
	Role string `json:"role,omitempty"`
	// CreatedAt is the timestamp when the user was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the user was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

User represents an n8n user account.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique user identifier.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email is the user email address.
- `FirstName` (`string`) — tag ``json:"firstName,omitempty"``: FirstName is the user's first name.
- `LastName` (`string`) — tag ``json:"lastName,omitempty"``: LastName is the user's last name.
- `IsPending` (`bool`) — tag ``json:"isPending,omitempty"``: IsPending reports whether the user has not yet accepted their invite.
- `MFAEnabled` (`bool`) — tag ``json:"mfaEnabled,omitempty"``: MFAEnabled reports whether multi-factor authentication is active.
- `Role` (`string`) — tag ``json:"role,omitempty"``: Role is the user's global role slug (for example, "global:admin").
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the user was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the user was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields across round-trips.

**Métodos:**

```go
func (u User) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [User] including any unknown fields in Extra.

```go
func (u *User) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [User] while preserving unknown fields in Extra.

#### `type UserCreateItem` (struct)

```go
type UserCreateItem struct {
	// Email is the invitee email address.
	Email string `json:"email"`
	// Role is the global role to assign ("global:admin", "global:member", "global:chatUser", or custom).
	Role string `json:"role,omitempty"`
}
```

UserCreateItem specifies one user to invite in [UsersService.Create].

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email is the invitee email address.
- `Role` (`string`) — tag ``json:"role,omitempty"``: Role is the global role to assign ("global:admin", "global:member", "global:chatUser", or custom).

#### `type UserCreateResult` (struct)

```go
type UserCreateResult struct {
	// User holds the created user details when creation succeeded.
	User *CreatedUser `json:"user,omitempty"`
	// Error holds an error message if creating this user failed.
	Error string `json:"error,omitempty"`
}
```

UserCreateResult represents one per-user outcome returned by
[UsersService.Create].

**Campos:**

- `User` (`*CreatedUser`) — tag ``json:"user,omitempty"``: User holds the created user details when creation succeeded.
- `Error` (`string`) — tag ``json:"error,omitempty"``: Error holds an error message if creating this user failed.

#### `type UserListOptions` (struct)

```go
type UserListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// IncludeRole includes the user's role field when true.
	IncludeRole *bool
	// ProjectID filters users belonging to a specific project.
	ProjectID string
}
```

UserListOptions configures [UsersService.List] and [UsersService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `IncludeRole` (`*bool`): IncludeRole includes the user's role field when true.
- `ProjectID` (`string`): ProjectID filters users belonging to a specific project.

#### `type UserRoleChangeRequest` (struct)

```go
type UserRoleChangeRequest struct {
	// NewRoleName is the target global role slug.
	NewRoleName string `json:"newRoleName"`
}
```

UserRoleChangeRequest holds parameters for [UsersService.ChangeRole].

**Campos:**

- `NewRoleName` (`string`) — tag ``json:"newRoleName"``: NewRoleName is the target global role slug.

#### `type UsersService` (struct)

```go
type UsersService struct {
	// client is the owning SDK client.
	client *Client
}
```

UsersService provides operations on n8n users and instance roles.

**Métodos:**

```go
func (s *UsersService) All(ctx context.Context, opts UserListOptions) iter.Seq2[User, error]
```

- **Parâmetros:** `ctx context.Context`, `opts UserListOptions`
- **Retornos:** `iter.Seq2[User, error]`

All returns an iterator over all users matching opts.

```go
func (s *UsersService) ChangeRole(ctx context.Context, userID string, in UserRoleChangeRequest, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `userID string`, `in UserRoleChangeRequest`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

ChangeRole changes a user's global role.

```go
func (s *UsersService) Create(ctx context.Context, in []UserCreateItem, opts ...CallOption) ([]UserCreateResult, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in []UserCreateItem`, `opts ...CallOption`
- **Retornos:** `[]UserCreateResult`, `*Response`, `error`

Create creates and invites one or more users. Because this may send
invitation emails to people, it is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *UsersService) Delete(ctx context.Context, userID, transferID string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `userID string`, `transferID string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a user account, optionally transferring owned
resources to transferID. This operation deletes data and is never retried
automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *UsersService) Get(ctx context.Context, userID string, includeRole *bool) (*User, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `userID string`, `includeRole *bool`
- **Retornos:** `*User`, `*Response`, `error`

Get retrieves a user by ID or email.

```go
func (s *UsersService) List(ctx context.Context, opts UserListOptions) (Page[User], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts UserListOptions`
- **Retornos:** `Page[User]`, `*Response`, `error`

List returns a single page of users.

#### `type Variable` (struct)

```go
type Variable struct {
	// ID is the unique variable identifier.
	ID string `json:"id,omitempty"`
	// Key is the variable name referenced in expressions ($vars.<key>).
	Key string `json:"key"`
	// Value is the variable value.
	Value string `json:"value"`
	// Type is the variable type (typically "string").
	Type string `json:"type,omitempty"`
	// ProjectID optionally scopes the variable to a specific project.
	ProjectID Nullable[string] `json:"projectId,omitzero"`
	// Project holds embedded project metadata when returned by list endpoints.
	Project *Project `json:"project,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Variable represents an n8n custom variable.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique variable identifier.
- `Key` (`string`) — tag ``json:"key"``: Key is the variable name referenced in expressions ($vars.<key>).
- `Value` (`string`) — tag ``json:"value"``: Value is the variable value.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the variable type (typically "string").
- `ProjectID` (`Nullable[string]`) — tag ``json:"projectId,omitzero"``: ProjectID optionally scopes the variable to a specific project.
- `Project` (`*Project`) — tag ``json:"project,omitempty"``: Project holds embedded project metadata when returned by list endpoints.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (v Variable) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Variable] including any unknown fields preserved in Extra.

```go
func (v *Variable) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Variable] and preserves unknown fields in Extra.

#### `type VariableListOptions` (struct)

```go
type VariableListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// ProjectID filters variables belonging to a specific project.
	ProjectID string
	// State filters variables by state (for example, "empty").
	State string
}
```

VariableListOptions configures [VariablesService.List] and
[VariablesService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `ProjectID` (`string`): ProjectID filters variables belonging to a specific project.
- `State` (`string`): State filters variables by state (for example, "empty").

#### `type VariablesService` (struct)

```go
type VariablesService struct {
	// client is the owning SDK client.
	client *Client
}
```

VariablesService provides CRUD operations on n8n instance and project
variables. Requires a paid n8n Enterprise license.

**Métodos:**

```go
func (s *VariablesService) All(ctx context.Context, opts VariableListOptions) iter.Seq2[Variable, error]
```

- **Parâmetros:** `ctx context.Context`, `opts VariableListOptions`
- **Retornos:** `iter.Seq2[Variable, error]`

All returns an iterator over all variables matching opts. Requires a paid n8n
Enterprise license.

```go
func (s *VariablesService) Create(ctx context.Context, in Variable, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in Variable`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Create creates a new variable. Requires a paid n8n Enterprise license.
Read-only fields and Extra on in are omitted.

```go
func (s *VariablesService) Delete(ctx context.Context, id string, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Delete permanently deletes a variable by ID. Requires a paid n8n Enterprise
license. This operation deletes data and is never retried automatically
unless [WithIdempotencyKey] is supplied.

```go
func (s *VariablesService) List(ctx context.Context, opts VariableListOptions) (Page[Variable], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts VariableListOptions`
- **Retornos:** `Page[Variable]`, `*Response`, `error`

List returns a single page of variables. Requires a paid n8n Enterprise
license.

```go
func (s *VariablesService) Update(ctx context.Context, id string, in Variable, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `in Variable`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Update updates an existing variable by ID. Requires a paid n8n Enterprise
license. Read-only fields and Extra on in are omitted.

#### `type WebhookAuth` (struct)

```go
type WebhookAuth struct {
	// apply attaches credentials to req.
	apply func(req *http.Request) error
}
```

WebhookAuth configures per-call authentication for an n8n Webhook node.
Use [WebhookAuthNone], [WebhookAuthBasic], [WebhookAuthHeader], or
[WebhookAuthBearer].

**Construtores:**

```go
func WebhookAuthBasic(username string, password Secret) WebhookAuth
```

- **Parâmetros:** `username string`, `password Secret`
- **Retornos:** `WebhookAuth`

WebhookAuthBasic authenticates a webhook call with HTTP Basic Auth.

```go
func WebhookAuthBearer(token Secret) WebhookAuth
```

- **Parâmetros:** `token Secret`
- **Retornos:** `WebhookAuth`

WebhookAuthBearer authenticates a webhook call with "Authorization: Bearer
<token>" (matching n8n Webhook JWT Auth or n8n User Auth).

```go
func WebhookAuthHeader(name string, value Secret) WebhookAuth
```

- **Parâmetros:** `name string`, `value Secret`
- **Retornos:** `WebhookAuth`

WebhookAuthHeader authenticates a webhook call using a custom header name
and [Secret] value (matching n8n Webhook Header Auth).

```go
func WebhookAuthNone() WebhookAuth
```

- **Retornos:** `WebhookAuth`

WebhookAuthNone leaves the webhook request unauthenticated (matching a
Webhook node with Authentication = None).

#### `type WebhookRequest` (struct)

```go
type WebhookRequest struct {
	// Method is the HTTP method to send (defaults to POST when empty).
	Method string
	// Query holds optional URL query parameters.
	Query url.Values
	// Headers holds optional custom HTTP headers for this webhook call.
	Headers http.Header
	// Auth configures per-call webhook authentication (never uses X-N8N-API-KEY).
	Auth WebhookAuth
	// JSON marshals a Go value as an application/json request body.
	JSON any
	// Form encodes form fields as application/x-www-form-urlencoded.
	Form url.Values
	// RawBody sends raw bytes with RawContentType (default application/octet-stream).
	RawBody []byte
	// RawContentType sets the Content-Type header when RawBody is used.
	RawContentType string
	// MultipartFields holds text form fields for multipart/form-data requests.
	MultipartFields map[string]string
	// MultipartFiles holds streamed file attachments for multipart/form-data requests.
	MultipartFiles []MultipartFile
	// MaxResponseBytes caps the buffered response body size in [WebhooksService.Call],
	// [WebhooksService.CallTest], and [WebhooksService.CallWaiting] (defaults to
	// the client's maxResponseBytes).
	MaxResponseBytes int64
	// IdleTimeout sets the per-read inactivity timeout for streaming uploads and
	// responses (defaults to 30s).
	IdleTimeout time.Duration
}
```

WebhookRequest configures an outbound call to an n8n Webhook node.
Set at most one of JSON, Form, RawBody, or MultipartFields/MultipartFiles.

**Campos:**

- `Method` (`string`): Method is the HTTP method to send (defaults to POST when empty).
- `Query` (`url.Values`): Query holds optional URL query parameters.
- `Headers` (`http.Header`): Headers holds optional custom HTTP headers for this webhook call.
- `Auth` (`WebhookAuth`): Auth configures per-call webhook authentication (never uses X-N8N-API-KEY).
- `JSON` (`any`): JSON marshals a Go value as an application/json request body.
- `Form` (`url.Values`): Form encodes form fields as application/x-www-form-urlencoded.
- `RawBody` (`[]byte`): RawBody sends raw bytes with RawContentType (default application/octet-stream).
- `RawContentType` (`string`): RawContentType sets the Content-Type header when RawBody is used.
- `MultipartFields` (`map[string]string`): MultipartFields holds text form fields for multipart/form-data requests.
- `MultipartFiles` (`[]MultipartFile`): MultipartFiles holds streamed file attachments for multipart/form-data requests.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the buffered response body size in [WebhooksService.Call],
- `IdleTimeout` (`time.Duration`): IdleTimeout sets the per-read inactivity timeout for streaming uploads and

#### `type WebhookResponse` (struct)

```go
type WebhookResponse struct {
	// StatusCode is the HTTP status code returned by the webhook.
	StatusCode int
	// Header is a cloned copy of the response HTTP headers.
	Header http.Header
	// ContentType is the response Content-Type header value.
	ContentType string
	// Body holds the raw response bytes (JSON, text, or binary).
	Body []byte
}
```

WebhookResponse holds the buffered response returned by an n8n Webhook node
(JSON, text, or binary).

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the webhook.
- `Header` (`http.Header`): Header is a cloned copy of the response HTTP headers.
- `ContentType` (`string`): ContentType is the response Content-Type header value.
- `Body` (`[]byte`): Body holds the raw response bytes (JSON, text, or binary).

**Métodos:**

```go
func (r *WebhookResponse) DecodeJSON(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

DecodeJSON decodes the webhook response body as JSON into dst.

```go
func (r *WebhookResponse) Text() string
```

- **Retornos:** `string`

Text returns the response body as a string.

#### `type WebhookStream` (struct)

```go
type WebhookStream struct {
	// StatusCode is the HTTP status code returned by the webhook.
	StatusCode int
	// Header is a cloned copy of the response HTTP headers.
	Header http.Header
	// ContentType is the response Content-Type header value.
	ContentType string
	// Body streams the response bytes with the configured inactivity timeout.
	Body io.ReadCloser
}
```

WebhookStream holds a live streaming response returned by
[WebhooksService.CallRaw], [WebhooksService.CallTestRaw], or
[WebhooksService.CallWaitingRaw]. Callers MUST close Body when done.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the webhook.
- `Header` (`http.Header`): Header is a cloned copy of the response HTTP headers.
- `ContentType` (`string`): ContentType is the response Content-Type header value.
- `Body` (`io.ReadCloser`): Body streams the response bytes with the configured inactivity timeout.

**Métodos:**

```go
func (s *WebhookStream) Close() error
```

- **Retornos:** `error`

Close closes the underlying stream body.

#### `type WebhooksService` (struct)

```go
type WebhooksService struct {
	// client is the owning SDK client.
	client *Client
}
```

WebhooksService triggers n8n Webhook nodes on production (/webhook/{path}),
test (/webhook-test/{path}), and Wait-node (/webhook-waiting/{executionId})
endpoints.

Webhook calls NEVER send the client's Public API key (X-N8N-API-KEY) or
default Public API headers; each call uses its own [WebhookAuth]. Webhook
calls trigger workflow executions and are NEVER retried automatically.

**Métodos:**

```go
func (s *WebhooksService) Call(ctx context.Context, path string, in WebhookRequest) (*WebhookResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`, `in WebhookRequest`
- **Retornos:** `*WebhookResponse`, `error`

Call triggers a production webhook at <webhookBaseURL>/<webhookPath>/<path>.
Because this executes a workflow, it is never retried automatically and
never sends X-N8N-API-KEY.

```go
func (s *WebhooksService) CallProduction(ctx context.Context, path string, in WebhookRequest) (*WebhookResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`, `in WebhookRequest`
- **Retornos:** `*WebhookResponse`, `error`

CallProduction is an alias for [WebhooksService.Call].

```go
func (s *WebhooksService) CallRaw(ctx context.Context, path string, in WebhookRequest) (*WebhookStream, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`, `in WebhookRequest`
- **Retornos:** `*WebhookStream`, `error`

CallRaw triggers a production webhook and returns the live [WebhookStream]
for binary or chunked/SSE streaming responses. Callers must close the
returned stream. Never retried automatically and never sends X-N8N-API-KEY.

```go
func (s *WebhooksService) CallTest(ctx context.Context, path string, in WebhookRequest) (*WebhookResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`, `in WebhookRequest`
- **Retornos:** `*WebhookResponse`, `error`

CallTest triggers a test webhook at <webhookBaseURL>/<webhookTestPath>/<path>.
If the n8n editor is not actively listening for a test event (roughly a 120s
window), n8n returns HTTP 404 and CallTest returns an error matching both
[ErrWebhookNotRegistered] and [ErrNotFound]. Never retried automatically and
never sends X-N8N-API-KEY.

```go
func (s *WebhooksService) CallTestRaw(ctx context.Context, path string, in WebhookRequest) (*WebhookStream, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`, `in WebhookRequest`
- **Retornos:** `*WebhookStream`, `error`

CallTestRaw triggers a test webhook and returns the live [WebhookStream].
Callers must close the returned stream.

```go
func (s *WebhooksService) CallWaiting(ctx context.Context, executionID string, in WebhookRequest) (*WebhookResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `executionID string`, `in WebhookRequest`
- **Retornos:** `*WebhookResponse`, `error`

CallWaiting resumes a Wait node webhook at
<webhookBaseURL>/<webhookWaitingPath>/<executionID>. Never retried
automatically and never sends X-N8N-API-KEY.

```go
func (s *WebhooksService) CallWaitingRaw(ctx context.Context, executionID string, in WebhookRequest) (*WebhookStream, error)
```

- **Parâmetros:** `ctx context.Context`, `executionID string`, `in WebhookRequest`
- **Retornos:** `*WebhookStream`, `error`

CallWaitingRaw triggers a waiting webhook and returns the live
[WebhookStream]. Callers must close the returned stream.

#### `type Workflow` (struct)

```go
type Workflow struct {
	// ID is the unique workflow identifier.
	ID string `json:"id,omitempty"`
	// Name is the workflow display name.
	Name string `json:"name"`
	// Description is the optional workflow description.
	Description string `json:"description,omitempty"`
	// Active reports whether the workflow is currently active/published.
	Active bool `json:"active,omitempty"`
	// IsArchived reports whether the workflow is archived.
	IsArchived bool `json:"isArchived,omitempty"`
	// Nodes holds the list of workflow nodes.
	Nodes []WorkflowNode `json:"nodes"`
	// Connections holds the workflow node connection graph.
	Connections json.RawMessage `json:"connections"`
	// Settings holds execution and telemetry settings for the workflow.
	Settings *WorkflowSettings `json:"settings,omitempty"`
	// StaticData holds persisted static workflow data (object or JSON string).
	StaticData json.RawMessage `json:"staticData,omitempty"`
	// PinData holds pinned node test output data.
	PinData json.RawMessage `json:"pinData,omitempty"`
	// Meta holds instance and template metadata.
	Meta *WorkflowMeta `json:"meta,omitempty"`
	// NodeGroups holds visual node grouping definitions.
	NodeGroups []WorkflowNodeGroup `json:"nodeGroups,omitempty"`
	// Tags holds tags attached to the workflow.
	Tags []Tag `json:"tags,omitempty"`
	// Shared holds project sharing bindings for the workflow.
	Shared []SharedWorkflow `json:"shared,omitempty"`
	// ParentFolder holds the parent folder reference when includeParentFolder is true.
	ParentFolder *WorkflowParentFolder `json:"parentFolder,omitempty"`
	// ParentFolderID sets the parent folder when creating a workflow.
	ParentFolderID string `json:"parentFolderId,omitempty"`
	// ProjectID sets the target project when creating a workflow.
	ProjectID string `json:"projectId,omitempty"`
	// ActiveVersion holds the currently published workflow version snapshot.
	ActiveVersion *WorkflowVersion `json:"activeVersion,omitempty"`
	// ActiveVersionID is the identifier of the currently published version.
	ActiveVersionID string `json:"activeVersionId,omitempty"`
	// VersionID is the current workflow version identifier.
	VersionID string `json:"versionId,omitempty"`
	// VersionCounter is the monotonically increasing version counter.
	VersionCounter int `json:"versionCounter,omitempty"`
	// TriggerCount is the number of active trigger nodes in the workflow.
	TriggerCount int `json:"triggerCount,omitempty"`
	// SourceWorkflowID is the source workflow identifier if cloned or promoted.
	SourceWorkflowID string `json:"sourceWorkflowId,omitempty"`
	// CreatedAt is the timestamp when the workflow was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the workflow was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	// Because POST /workflows and PUT /workflows/{workflowId} enforce
	// additionalProperties: false at the root, root Extra fields are kept on
	// the struct for callers to inspect but are omitted from Create and Update
	// payloads. Unknown fields inside [WorkflowNode.Extra] and
	// [WorkflowSettings.Extra] are sent back on Create and Update.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Workflow represents an n8n workflow returned by or sent to the Public API.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique workflow identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the workflow display name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional workflow description.
- `Active` (`bool`) — tag ``json:"active,omitempty"``: Active reports whether the workflow is currently active/published.
- `IsArchived` (`bool`) — tag ``json:"isArchived,omitempty"``: IsArchived reports whether the workflow is archived.
- `Nodes` (`[]WorkflowNode`) — tag ``json:"nodes"``: Nodes holds the list of workflow nodes.
- `Connections` (`json.RawMessage`) — tag ``json:"connections"``: Connections holds the workflow node connection graph.
- `Settings` (`*WorkflowSettings`) — tag ``json:"settings,omitempty"``: Settings holds execution and telemetry settings for the workflow.
- `StaticData` (`json.RawMessage`) — tag ``json:"staticData,omitempty"``: StaticData holds persisted static workflow data (object or JSON string).
- `PinData` (`json.RawMessage`) — tag ``json:"pinData,omitempty"``: PinData holds pinned node test output data.
- `Meta` (`*WorkflowMeta`) — tag ``json:"meta,omitempty"``: Meta holds instance and template metadata.
- `NodeGroups` (`[]WorkflowNodeGroup`) — tag ``json:"nodeGroups,omitempty"``: NodeGroups holds visual node grouping definitions.
- `Tags` (`[]Tag`) — tag ``json:"tags,omitempty"``: Tags holds tags attached to the workflow.
- `Shared` (`[]SharedWorkflow`) — tag ``json:"shared,omitempty"``: Shared holds project sharing bindings for the workflow.
- `ParentFolder` (`*WorkflowParentFolder`) — tag ``json:"parentFolder,omitempty"``: ParentFolder holds the parent folder reference when includeParentFolder is true.
- `ParentFolderID` (`string`) — tag ``json:"parentFolderId,omitempty"``: ParentFolderID sets the parent folder when creating a workflow.
- `ProjectID` (`string`) — tag ``json:"projectId,omitempty"``: ProjectID sets the target project when creating a workflow.
- `ActiveVersion` (`*WorkflowVersion`) — tag ``json:"activeVersion,omitempty"``: ActiveVersion holds the currently published workflow version snapshot.
- `ActiveVersionID` (`string`) — tag ``json:"activeVersionId,omitempty"``: ActiveVersionID is the identifier of the currently published version.
- `VersionID` (`string`) — tag ``json:"versionId,omitempty"``: VersionID is the current workflow version identifier.
- `VersionCounter` (`int`) — tag ``json:"versionCounter,omitempty"``: VersionCounter is the monotonically increasing version counter.
- `TriggerCount` (`int`) — tag ``json:"triggerCount,omitempty"``: TriggerCount is the number of active trigger nodes in the workflow.
- `SourceWorkflowID` (`string`) — tag ``json:"sourceWorkflowId,omitempty"``: SourceWorkflowID is the source workflow identifier if cloned or promoted.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the workflow was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the workflow was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown top-level JSON fields returned by the API.

**Métodos:**

```go
func (w Workflow) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [Workflow] including any unknown fields in Extra.

```go
func (w *Workflow) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [Workflow] while preserving unknown fields in Extra.

#### `type WorkflowListOptions` (struct)

```go
type WorkflowListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Offset specifies a numeric pagination offset when supported.
	Offset int
	// Active filters by workflow active status when non-nil.
	Active *bool
	// IsArchived filters by workflow archived status when non-nil.
	IsArchived *bool
	// Tags filters by comma-separated tag names.
	Tags string
	// Name filters workflows by name.
	Name string
	// ProjectID filters workflows belonging to a specific project.
	ProjectID string
	// ExcludePinnedData omits pinData from returned workflows when true.
	ExcludePinnedData *bool
	// IncludeParentFolder includes parentFolder metadata when true.
	IncludeParentFolder *bool
	// SortBy specifies the field to sort by (e.g., "name", "updatedAt").
	SortBy string
	// SortOrder specifies the sort direction ("asc" or "desc").
	SortOrder string
}
```

WorkflowListOptions configures filtering, sorting, and pagination for
[WorkflowsService.List] and [WorkflowsService.All].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Offset` (`int`): Offset specifies a numeric pagination offset when supported.
- `Active` (`*bool`): Active filters by workflow active status when non-nil.
- `IsArchived` (`*bool`): IsArchived filters by workflow archived status when non-nil.
- `Tags` (`string`): Tags filters by comma-separated tag names.
- `Name` (`string`): Name filters workflows by name.
- `ProjectID` (`string`): ProjectID filters workflows belonging to a specific project.
- `ExcludePinnedData` (`*bool`): ExcludePinnedData omits pinData from returned workflows when true.
- `IncludeParentFolder` (`*bool`): IncludeParentFolder includes parentFolder metadata when true.
- `SortBy` (`string`): SortBy specifies the field to sort by (e.g., "name", "updatedAt").
- `SortOrder` (`string`): SortOrder specifies the sort direction ("asc" or "desc").

#### `type WorkflowMeta` (struct)

```go
type WorkflowMeta struct {
	// InstanceID is the n8n instance identifier.
	InstanceID string `json:"instanceId,omitempty"`
	// OnboardingID is the onboarding flow identifier, if any.
	OnboardingID string `json:"onboardingId,omitempty"`
	// TemplateCredsSetupCompleted reports whether template credentials setup finished.
	TemplateCredsSetupCompleted bool `json:"templateCredsSetupCompleted,omitempty"`
	// TemplateID is the template identifier from which the workflow was created.
	TemplateID string `json:"templateId,omitempty"`
}
```

WorkflowMeta holds instance and onboarding metadata attached to a workflow.

**Campos:**

- `InstanceID` (`string`) — tag ``json:"instanceId,omitempty"``: InstanceID is the n8n instance identifier.
- `OnboardingID` (`string`) — tag ``json:"onboardingId,omitempty"``: OnboardingID is the onboarding flow identifier, if any.
- `TemplateCredsSetupCompleted` (`bool`) — tag ``json:"templateCredsSetupCompleted,omitempty"``: TemplateCredsSetupCompleted reports whether template credentials setup finished.
- `TemplateID` (`string`) — tag ``json:"templateId,omitempty"``: TemplateID is the template identifier from which the workflow was created.

#### `type WorkflowNode` (struct)

```go
type WorkflowNode struct {
	// ID is the unique node identifier within the workflow.
	ID string `json:"id,omitempty"`
	// Name is the display name of the node.
	Name string `json:"name,omitempty"`
	// Type is the n8n node type identifier (for example, "n8n-nodes-base.webhook").
	Type string `json:"type,omitempty"`
	// TypeVersion is the node type version number.
	TypeVersion float64 `json:"typeVersion,omitempty"`
	// Position is the [x, y] canvas coordinate pair.
	Position []float64 `json:"position,omitempty"`
	// Parameters holds node-specific configuration parameters.
	Parameters json.RawMessage `json:"parameters,omitempty"`
	// Credentials holds credential references bound to this node.
	Credentials json.RawMessage `json:"credentials,omitempty"`
	// Disabled reports whether the node is disabled.
	Disabled bool `json:"disabled,omitempty"`
	// Notes holds user notes attached to the node.
	Notes string `json:"notes,omitempty"`
	// NotesInFlow reports whether notes are displayed on the canvas.
	NotesInFlow bool `json:"notesInFlow,omitempty"`
	// ExecuteOnce reports whether the node executes only once for all items.
	ExecuteOnce bool `json:"executeOnce,omitempty"`
	// AlwaysOutputData reports whether the node outputs an empty item on no data.
	AlwaysOutputData bool `json:"alwaysOutputData,omitempty"`
	// ContinueOnFail reports whether execution continues if the node fails.
	ContinueOnFail bool `json:"continueOnFail,omitempty"`
	// OnError configures the node error handling strategy.
	OnError string `json:"onError,omitempty"`
	// RetryOnFail reports whether the node retries automatically on failure.
	RetryOnFail bool `json:"retryOnFail,omitempty"`
	// MaxTries is the maximum number of retry attempts for the node.
	MaxTries int `json:"maxTries,omitempty"`
	// WaitBetweenTries is the delay in milliseconds between retries.
	WaitBetweenTries int `json:"waitBetweenTries,omitempty"`
	// WebhookID is the webhook identifier for trigger nodes.
	WebhookID string `json:"webhookId,omitempty"`
	// ExtendsCredential is the base credential type extended by custom HTTP auth.
	ExtendsCredential string `json:"extendsCredential,omitempty"`
	// CustomTelemetryTags holds custom telemetry tags attached to the node.
	CustomTelemetryTags *NodeCustomTelemetryTags `json:"customTelemetryTags,omitempty"`
	// CreatedAt is the node creation timestamp when present.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the node last update timestamp when present.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Extra preserves unknown JSON fields on a workflow node across round-trips,
	// including when saving via [WorkflowsService.Create] and [WorkflowsService.Update].
	Extra map[string]json.RawMessage `json:"-"`
}
```

WorkflowNode represents a single node inside an n8n workflow definition.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``: ID is the unique node identifier within the workflow.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the display name of the node.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the n8n node type identifier (for example, "n8n-nodes-base.webhook").
- `TypeVersion` (`float64`) — tag ``json:"typeVersion,omitempty"``: TypeVersion is the node type version number.
- `Position` (`[]float64`) — tag ``json:"position,omitempty"``: Position is the [x, y] canvas coordinate pair.
- `Parameters` (`json.RawMessage`) — tag ``json:"parameters,omitempty"``: Parameters holds node-specific configuration parameters.
- `Credentials` (`json.RawMessage`) — tag ``json:"credentials,omitempty"``: Credentials holds credential references bound to this node.
- `Disabled` (`bool`) — tag ``json:"disabled,omitempty"``: Disabled reports whether the node is disabled.
- `Notes` (`string`) — tag ``json:"notes,omitempty"``: Notes holds user notes attached to the node.
- `NotesInFlow` (`bool`) — tag ``json:"notesInFlow,omitempty"``: NotesInFlow reports whether notes are displayed on the canvas.
- `ExecuteOnce` (`bool`) — tag ``json:"executeOnce,omitempty"``: ExecuteOnce reports whether the node executes only once for all items.
- `AlwaysOutputData` (`bool`) — tag ``json:"alwaysOutputData,omitempty"``: AlwaysOutputData reports whether the node outputs an empty item on no data.
- `ContinueOnFail` (`bool`) — tag ``json:"continueOnFail,omitempty"``: ContinueOnFail reports whether execution continues if the node fails.
- `OnError` (`string`) — tag ``json:"onError,omitempty"``: OnError configures the node error handling strategy.
- `RetryOnFail` (`bool`) — tag ``json:"retryOnFail,omitempty"``: RetryOnFail reports whether the node retries automatically on failure.
- `MaxTries` (`int`) — tag ``json:"maxTries,omitempty"``: MaxTries is the maximum number of retry attempts for the node.
- `WaitBetweenTries` (`int`) — tag ``json:"waitBetweenTries,omitempty"``: WaitBetweenTries is the delay in milliseconds between retries.
- `WebhookID` (`string`) — tag ``json:"webhookId,omitempty"``: WebhookID is the webhook identifier for trigger nodes.
- `ExtendsCredential` (`string`) — tag ``json:"extendsCredential,omitempty"``: ExtendsCredential is the base credential type extended by custom HTTP auth.
- `CustomTelemetryTags` (`*NodeCustomTelemetryTags`) — tag ``json:"customTelemetryTags,omitempty"``: CustomTelemetryTags holds custom telemetry tags attached to the node.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the node creation timestamp when present.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the node last update timestamp when present.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields on a workflow node across round-trips,

**Métodos:**

```go
func (n WorkflowNode) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes a [WorkflowNode] including any unknown fields preserved in Extra.

```go
func (n *WorkflowNode) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a [WorkflowNode] while preserving unknown fields in Extra.

#### `type WorkflowNodeGroup` (struct)

```go
type WorkflowNodeGroup struct {
	// ID is the unique node group identifier.
	ID string `json:"id"`
	// Name is the node group display name.
	Name string `json:"name"`
	// Description is the optional group description.
	Description string `json:"description,omitempty"`
	// NodeIDs lists the identifiers of nodes belonging to this group.
	NodeIDs []string `json:"nodeIds"`
}
```

WorkflowNodeGroup represents a named group of nodes on the workflow canvas.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique node group identifier.
- `Name` (`string`) — tag ``json:"name"``: Name is the node group display name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional group description.
- `NodeIDs` (`[]string`) — tag ``json:"nodeIds"``: NodeIDs lists the identifiers of nodes belonging to this group.

#### `type WorkflowParentFolder` (struct)

```go
type WorkflowParentFolder struct {
	// ID is the parent folder identifier.
	ID string `json:"id"`
}
```

WorkflowParentFolder references the folder containing a workflow.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the parent folder identifier.

#### `type WorkflowPublicationStatus` (struct)

```go
type WorkflowPublicationStatus struct {
	// Status is the publication state ("in_progress", "published", "partial",
	// "failed", or "not_published").
	Status string `json:"status"`
	// VersionID is the version identifier being queried, if any.
	VersionID string `json:"versionId,omitempty"`
	// LiveVersionID is the currently live version identifier, if any.
	LiveVersionID string `json:"liveVersionId,omitempty"`
	// PendingVersionID is the version identifier pending publication, if any.
	PendingVersionID string `json:"pendingVersionId,omitempty"`
	// ErrorMessage holds an error message if publication failed.
	ErrorMessage string `json:"errorMessage,omitempty"`
	// Triggers lists activation statuses for each trigger node in the workflow.
	Triggers []WorkflowTriggerStatus `json:"triggers,omitempty"`
}
```

WorkflowPublicationStatus describes the current publication state of a
workflow (n8n v3+).

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status is the publication state ("in_progress", "published", "partial",
- `VersionID` (`string`) — tag ``json:"versionId,omitempty"``: VersionID is the version identifier being queried, if any.
- `LiveVersionID` (`string`) — tag ``json:"liveVersionId,omitempty"``: LiveVersionID is the currently live version identifier, if any.
- `PendingVersionID` (`string`) — tag ``json:"pendingVersionId,omitempty"``: PendingVersionID is the version identifier pending publication, if any.
- `ErrorMessage` (`string`) — tag ``json:"errorMessage,omitempty"``: ErrorMessage holds an error message if publication failed.
- `Triggers` (`[]WorkflowTriggerStatus`) — tag ``json:"triggers,omitempty"``: Triggers lists activation statuses for each trigger node in the workflow.

#### `type WorkflowPublishHistoryEntry` (struct)

```go
type WorkflowPublishHistoryEntry struct {
	// ID is the unique history entry identifier.
	ID FlexID `json:"id"`
	// WorkflowID is the workflow identifier.
	WorkflowID string `json:"workflowId"`
	// VersionID is the version identifier associated with the event.
	VersionID string `json:"versionId,omitempty"`
	// Event is the event kind ("activated" or "deactivated").
	Event string `json:"event"`
	// UserID is the identifier of the user who triggered the event, if any.
	UserID string `json:"userId,omitempty"`
	// CreatedAt is the timestamp when the event occurred.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
}
```

WorkflowPublishHistoryEntry records a single activation or deactivation event
for a workflow version.

**Campos:**

- `ID` (`FlexID`) — tag ``json:"id"``: ID is the unique history entry identifier.
- `WorkflowID` (`string`) — tag ``json:"workflowId"``: WorkflowID is the workflow identifier.
- `VersionID` (`string`) — tag ``json:"versionId,omitempty"``: VersionID is the version identifier associated with the event.
- `Event` (`string`) — tag ``json:"event"``: Event is the event kind ("activated" or "deactivated").
- `UserID` (`string`) — tag ``json:"userId,omitempty"``: UserID is the identifier of the user who triggered the event, if any.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the event occurred.

#### `type WorkflowPublishRequest` (struct)

```go
type WorkflowPublishRequest struct {
	// VersionID is the optional workflow version ID to publish.
	VersionID string `json:"versionId,omitempty"`
	// Name is an optional publication version name.
	Name string `json:"name,omitempty"`
	// Description is an optional publication version description.
	Description string `json:"description,omitempty"`
}
```

WorkflowPublishRequest configures [WorkflowsService.Publish].

**Campos:**

- `VersionID` (`string`) — tag ``json:"versionId,omitempty"``: VersionID is the optional workflow version ID to publish.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is an optional publication version name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is an optional publication version description.

#### `type WorkflowSettings` (struct)

```go
type WorkflowSettings struct {
	// AvailableInMCP exposes the workflow as an MCP tool when true.
	AvailableInMCP *bool `json:"availableInMCP,omitempty"`
	// BinaryMode configures binary data storage mode ("separate" or "combined").
	BinaryMode string `json:"binaryMode,omitempty"`
	// CallerIds lists comma-separated workflow IDs allowed to call this workflow.
	CallerIds string `json:"callerIds,omitempty"`
	// CallerPolicy controls which workflows may execute this workflow
	// ("any", "none", "workflowsFromAList", "workflowsFromSameOwner").
	CallerPolicy string `json:"callerPolicy,omitempty"`
	// CredentialResolverID identifies a custom credential resolver.
	CredentialResolverID string `json:"credentialResolverId,omitempty"`
	// CustomTelemetryTags holds key-value telemetry tags for the workflow.
	CustomTelemetryTags []TelemetryTag `json:"customTelemetryTags,omitempty"`
	// EngineType selects the workflow execution engine type, if set.
	EngineType string `json:"engineType,omitempty"`
	// ErrorWorkflow is the workflow ID invoked when this workflow fails.
	ErrorWorkflow string `json:"errorWorkflow,omitempty"`
	// ExecutionOrder specifies execution order (for example, "v1").
	ExecutionOrder string `json:"executionOrder,omitempty"`
	// ExecutionTimeout sets the maximum execution duration in seconds.
	ExecutionTimeout *int `json:"executionTimeout,omitempty"`
	// RedactCallerExecutions redacts execution data for caller workflows.
	RedactCallerExecutions *bool `json:"redactCallerExecutions,omitempty"`
	// RedactionPolicy controls execution data redaction
	// ("none", "non-manual", "manual-only", "all").
	RedactionPolicy string `json:"redactionPolicy,omitempty"`
	// SaveDataErrorExecution controls saving failed executions ("DEFAULT", "all", "none").
	SaveDataErrorExecution string `json:"saveDataErrorExecution,omitempty"`
	// SaveDataSuccessExecution controls saving successful executions ("DEFAULT", "all", "none").
	SaveDataSuccessExecution string `json:"saveDataSuccessExecution,omitempty"`
	// SaveExecutionProgress controls saving intermediate execution progress
	// (boolean or "DEFAULT").
	SaveExecutionProgress BoolOrDefault `json:"saveExecutionProgress,omitzero"`
	// SaveManualExecutions controls saving manual executions (boolean or "DEFAULT").
	SaveManualExecutions BoolOrDefault `json:"saveManualExecutions,omitzero"`
	// TimeSavedMode configures time-saved estimation ("fixed" or "dynamic").
	TimeSavedMode string `json:"timeSavedMode,omitempty"`
	// TimeSavedPerExecution is the estimated minutes saved per execution.
	TimeSavedPerExecution *float64 `json:"timeSavedPerExecution,omitempty"`
	// Timezone is the IANA timezone name used by schedule triggers.
	Timezone string `json:"timezone,omitempty"`
	// Extra preserves unknown JSON fields in workflow settings across round-trips,
	// including when saving via [WorkflowsService.Create] and [WorkflowsService.Update].
	Extra map[string]json.RawMessage `json:"-"`
}
```

WorkflowSettings configures execution behavior, saving policies, and
telemetry for a workflow.

**Campos:**

- `AvailableInMCP` (`*bool`) — tag ``json:"availableInMCP,omitempty"``: AvailableInMCP exposes the workflow as an MCP tool when true.
- `BinaryMode` (`string`) — tag ``json:"binaryMode,omitempty"``: BinaryMode configures binary data storage mode ("separate" or "combined").
- `CallerIds` (`string`) — tag ``json:"callerIds,omitempty"``: CallerIds lists comma-separated workflow IDs allowed to call this workflow.
- `CallerPolicy` (`string`) — tag ``json:"callerPolicy,omitempty"``: CallerPolicy controls which workflows may execute this workflow
- `CredentialResolverID` (`string`) — tag ``json:"credentialResolverId,omitempty"``: CredentialResolverID identifies a custom credential resolver.
- `CustomTelemetryTags` (`[]TelemetryTag`) — tag ``json:"customTelemetryTags,omitempty"``: CustomTelemetryTags holds key-value telemetry tags for the workflow.
- `EngineType` (`string`) — tag ``json:"engineType,omitempty"``: EngineType selects the workflow execution engine type, if set.
- `ErrorWorkflow` (`string`) — tag ``json:"errorWorkflow,omitempty"``: ErrorWorkflow is the workflow ID invoked when this workflow fails.
- `ExecutionOrder` (`string`) — tag ``json:"executionOrder,omitempty"``: ExecutionOrder specifies execution order (for example, "v1").
- `ExecutionTimeout` (`*int`) — tag ``json:"executionTimeout,omitempty"``: ExecutionTimeout sets the maximum execution duration in seconds.
- `RedactCallerExecutions` (`*bool`) — tag ``json:"redactCallerExecutions,omitempty"``: RedactCallerExecutions redacts execution data for caller workflows.
- `RedactionPolicy` (`string`) — tag ``json:"redactionPolicy,omitempty"``: RedactionPolicy controls execution data redaction
- `SaveDataErrorExecution` (`string`) — tag ``json:"saveDataErrorExecution,omitempty"``: SaveDataErrorExecution controls saving failed executions ("DEFAULT", "all", "none").
- `SaveDataSuccessExecution` (`string`) — tag ``json:"saveDataSuccessExecution,omitempty"``: SaveDataSuccessExecution controls saving successful executions ("DEFAULT", "all", "none").
- `SaveExecutionProgress` (`BoolOrDefault`) — tag ``json:"saveExecutionProgress,omitzero"``: SaveExecutionProgress controls saving intermediate execution progress
- `SaveManualExecutions` (`BoolOrDefault`) — tag ``json:"saveManualExecutions,omitzero"``: SaveManualExecutions controls saving manual executions (boolean or "DEFAULT").
- `TimeSavedMode` (`string`) — tag ``json:"timeSavedMode,omitempty"``: TimeSavedMode configures time-saved estimation ("fixed" or "dynamic").
- `TimeSavedPerExecution` (`*float64`) — tag ``json:"timeSavedPerExecution,omitempty"``: TimeSavedPerExecution is the estimated minutes saved per execution.
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``: Timezone is the IANA timezone name used by schedule triggers.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields in workflow settings across round-trips,

**Métodos:**

```go
func (s WorkflowSettings) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes [WorkflowSettings] including any unknown fields preserved in Extra.

```go
func (s *WorkflowSettings) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes [WorkflowSettings] while preserving unknown fields in Extra.

#### `type WorkflowTestCase` (struct)

```go
type WorkflowTestCase struct {
	// ID is the unique test case identifier.
	ID string `json:"id"`
	// Status is the test case status ("new", "running", "evaluation_running",
	// "success", "error", "warning", "cancelled").
	Status string `json:"status"`
	// ExecutionID is the associated workflow execution identifier, if any.
	ExecutionID *int64 `json:"executionId,omitempty"`
	// Inputs holds the test case input payload.
	Inputs json.RawMessage `json:"inputs,omitempty"`
	// Outputs holds the test case output payload.
	Outputs json.RawMessage `json:"outputs,omitempty"`
	// Metrics holds per-case evaluation metrics.
	Metrics json.RawMessage `json:"metrics,omitempty"`
	// ErrorCode holds the error code if the test case failed.
	ErrorCode string `json:"errorCode,omitempty"`
	// ErrorDetails holds structured error details if the test case failed.
	ErrorDetails json.RawMessage `json:"errorDetails,omitempty"`
	// RunAt is the timestamp when the test case started.
	RunAt *time.Time `json:"runAt,omitempty"`
	// CompletedAt is the timestamp when the test case completed.
	CompletedAt *time.Time `json:"completedAt,omitempty"`
}
```

WorkflowTestCase represents a single test case result within a
[WorkflowTestRun].

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique test case identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the test case status ("new", "running", "evaluation_running",
- `ExecutionID` (`*int64`) — tag ``json:"executionId,omitempty"``: ExecutionID is the associated workflow execution identifier, if any.
- `Inputs` (`json.RawMessage`) — tag ``json:"inputs,omitempty"``: Inputs holds the test case input payload.
- `Outputs` (`json.RawMessage`) — tag ``json:"outputs,omitempty"``: Outputs holds the test case output payload.
- `Metrics` (`json.RawMessage`) — tag ``json:"metrics,omitempty"``: Metrics holds per-case evaluation metrics.
- `ErrorCode` (`string`) — tag ``json:"errorCode,omitempty"``: ErrorCode holds the error code if the test case failed.
- `ErrorDetails` (`json.RawMessage`) — tag ``json:"errorDetails,omitempty"``: ErrorDetails holds structured error details if the test case failed.
- `RunAt` (`*time.Time`) — tag ``json:"runAt,omitempty"``: RunAt is the timestamp when the test case started.
- `CompletedAt` (`*time.Time`) — tag ``json:"completedAt,omitempty"``: CompletedAt is the timestamp when the test case completed.

#### `type WorkflowTestRun` (struct)

```go
type WorkflowTestRun struct {
	// ID is the unique test run identifier.
	ID string `json:"id"`
	// Status is the run status ("new", "running", "completed", "error", "cancelled").
	Status string `json:"status"`
	// FinalResult is the final evaluation result ("success", "error", "warning", or "").
	FinalResult string `json:"finalResult,omitempty"`
	// TestCaseCount is the total number of test cases in the run.
	TestCaseCount int `json:"testCaseCount,omitempty"`
	// Metrics holds aggregated evaluation metrics.
	Metrics json.RawMessage `json:"metrics,omitempty"`
	// ErrorCode holds the error code when the run failed.
	ErrorCode string `json:"errorCode,omitempty"`
	// ErrorDetails holds structured error details when the run failed.
	ErrorDetails json.RawMessage `json:"errorDetails,omitempty"`
	// RunAt is the timestamp when the test run started executing.
	RunAt *time.Time `json:"runAt,omitempty"`
	// CompletedAt is the timestamp when the test run finished.
	CompletedAt *time.Time `json:"completedAt,omitempty"`
	// CreatedAt is the timestamp when the test run was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the test run was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}
```

WorkflowTestRun represents an evaluation test run for a workflow.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique test run identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the run status ("new", "running", "completed", "error", "cancelled").
- `FinalResult` (`string`) — tag ``json:"finalResult,omitempty"``: FinalResult is the final evaluation result ("success", "error", "warning", or "").
- `TestCaseCount` (`int`) — tag ``json:"testCaseCount,omitempty"``: TestCaseCount is the total number of test cases in the run.
- `Metrics` (`json.RawMessage`) — tag ``json:"metrics,omitempty"``: Metrics holds aggregated evaluation metrics.
- `ErrorCode` (`string`) — tag ``json:"errorCode,omitempty"``: ErrorCode holds the error code when the run failed.
- `ErrorDetails` (`json.RawMessage`) — tag ``json:"errorDetails,omitempty"``: ErrorDetails holds structured error details when the run failed.
- `RunAt` (`*time.Time`) — tag ``json:"runAt,omitempty"``: RunAt is the timestamp when the test run started executing.
- `CompletedAt` (`*time.Time`) — tag ``json:"completedAt,omitempty"``: CompletedAt is the timestamp when the test run finished.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the test run was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the test run was last updated.

#### `type WorkflowTestRunsListOptions` (struct)

```go
type WorkflowTestRunsListOptions struct {
	// ListOptions configures limit and cursor pagination.
	ListOptions
	// Status filters test runs by status ("new", "running", "completed", "error", "cancelled").
	Status string
}
```

WorkflowTestRunsListOptions configures [WorkflowsService.ListTestRuns].

**Campos:**

- `ListOptions` (`ListOptions`): ListOptions configures limit and cursor pagination.
- `Status` (`string`): Status filters test runs by status ("new", "running", "completed", "error", "cancelled").

#### `type WorkflowTriggerStatus` (struct)

```go
type WorkflowTriggerStatus struct {
	// NodeID is the trigger node identifier.
	NodeID string `json:"nodeId"`
	// Status is the trigger activation status ("activated" or "failed").
	Status string `json:"status"`
	// ErrorMessage holds the error detail when Status is "failed".
	ErrorMessage string `json:"errorMessage,omitempty"`
}
```

WorkflowTriggerStatus describes the activation status of a single trigger
node during workflow publication (n8n v3+).

**Campos:**

- `NodeID` (`string`) — tag ``json:"nodeId"``: NodeID is the trigger node identifier.
- `Status` (`string`) — tag ``json:"status"``: Status is the trigger activation status ("activated" or "failed").
- `ErrorMessage` (`string`) — tag ``json:"errorMessage,omitempty"``: ErrorMessage holds the error detail when Status is "failed".

#### `type WorkflowVersion` (struct)

```go
type WorkflowVersion struct {
	// VersionID is the unique version identifier.
	VersionID string `json:"versionId"`
	// WorkflowID is the owning workflow identifier.
	WorkflowID string `json:"workflowId"`
	// Name is the optional version name.
	Name string `json:"name,omitempty"`
	// Description is the optional version description.
	Description string `json:"description,omitempty"`
	// Authors is the author summary string for this version.
	Authors string `json:"authors,omitempty"`
	// Autosaved reports whether the version was created by autosave.
	Autosaved bool `json:"autosaved,omitempty"`
	// Nodes holds the nodes in this version snapshot.
	Nodes []WorkflowNode `json:"nodes,omitempty"`
	// Connections holds the node connections in this version snapshot.
	Connections json.RawMessage `json:"connections,omitempty"`
	// NodeGroups holds the node groups in this version snapshot.
	NodeGroups []WorkflowNodeGroup `json:"nodeGroups,omitempty"`
	// WorkflowPublishHistory holds activation/deactivation events for this version.
	WorkflowPublishHistory []WorkflowPublishHistoryEntry `json:"workflowPublishHistory,omitempty"`
	// CreatedAt is the timestamp when the version was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// UpdatedAt is the timestamp when the version was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}
```

WorkflowVersion represents a version snapshot of a workflow.

**Campos:**

- `VersionID` (`string`) — tag ``json:"versionId"``: VersionID is the unique version identifier.
- `WorkflowID` (`string`) — tag ``json:"workflowId"``: WorkflowID is the owning workflow identifier.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name is the optional version name.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description is the optional version description.
- `Authors` (`string`) — tag ``json:"authors,omitempty"``: Authors is the author summary string for this version.
- `Autosaved` (`bool`) — tag ``json:"autosaved,omitempty"``: Autosaved reports whether the version was created by autosave.
- `Nodes` (`[]WorkflowNode`) — tag ``json:"nodes,omitempty"``: Nodes holds the nodes in this version snapshot.
- `Connections` (`json.RawMessage`) — tag ``json:"connections,omitempty"``: Connections holds the node connections in this version snapshot.
- `NodeGroups` (`[]WorkflowNodeGroup`) — tag ``json:"nodeGroups,omitempty"``: NodeGroups holds the node groups in this version snapshot.
- `WorkflowPublishHistory` (`[]WorkflowPublishHistoryEntry`) — tag ``json:"workflowPublishHistory,omitempty"``: WorkflowPublishHistory holds activation/deactivation events for this version.
- `CreatedAt` (`*time.Time`) — tag ``json:"createdAt,omitempty"``: CreatedAt is the timestamp when the version was created.
- `UpdatedAt` (`*time.Time`) — tag ``json:"updatedAt,omitempty"``: UpdatedAt is the timestamp when the version was last updated.

#### `type WorkflowsService` (struct)

```go
type WorkflowsService struct {
	// client is the owning SDK client.
	client *Client
}
```

WorkflowsService provides operations on n8n workflows, publication,
versions, tags, dependencies, and evaluation test runs.

**Métodos:**

```go
func (s *WorkflowsService) Activate(ctx context.Context, workflowID string, in *WorkflowPublishRequest, opts ...CallOption) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `in *WorkflowPublishRequest`, `opts ...CallOption`
- **Retornos:** `*Workflow`, `*Response`, `error`

Activate activates a workflow (v2 compatibility endpoint; prefer
[WorkflowsService.Publish] on modern n8n instances). Because activation
enables triggers that may execute workflows, it is never retried
automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *WorkflowsService) All(ctx context.Context, opts WorkflowListOptions) iter.Seq2[Workflow, error]
```

- **Parâmetros:** `ctx context.Context`, `opts WorkflowListOptions`
- **Retornos:** `iter.Seq2[Workflow, error]`

All returns an iterator over all workflows matching opts.

```go
func (s *WorkflowsService) Archive(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `opts ...CallOption`
- **Retornos:** `*Workflow`, `*Response`, `error`

Archive archives a workflow.

```go
func (s *WorkflowsService) CancelTestRun(ctx context.Context, workflowID, runID string, opts ...CallOption) (*WorkflowTestRun, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `runID string`, `opts ...CallOption`
- **Retornos:** `*WorkflowTestRun`, `*Response`, `error`

CancelTestRun cancels a running evaluation test run.

```go
func (s *WorkflowsService) Create(ctx context.Context, in Workflow, opts ...CallOption) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `in Workflow`, `opts ...CallOption`
- **Retornos:** `*Workflow`, `*Response`, `error`

Create creates a new workflow. Read-only fields and root [Workflow.Extra] are
omitted to satisfy the OpenAPI write schema, while unknown fields in
[WorkflowNode.Extra] and [WorkflowSettings.Extra] are sent. Pass
[WithIdempotencyKey] to allow safe retries on transient failures.

```go
func (s *WorkflowsService) CreateTestRun(ctx context.Context, workflowID string, opts ...CallOption) (*WorkflowTestRun, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `opts ...CallOption`
- **Retornos:** `*WorkflowTestRun`, `*Response`, `error`

CreateTestRun starts a new evaluation test run for a workflow. Because this
executes the workflow, it is never retried automatically unless
[WithIdempotencyKey] is supplied.

```go
func (s *WorkflowsService) Deactivate(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `opts ...CallOption`
- **Retornos:** `*Workflow`, `*Response`, `error`

Deactivate deactivates a workflow (v2 compatibility endpoint; prefer
[WorkflowsService.Unpublish] on modern n8n instances).

```go
func (s *WorkflowsService) Delete(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `opts ...CallOption`
- **Retornos:** `*Workflow`, `*Response`, `error`

Delete permanently deletes a workflow. This operation deletes data and is
never retried automatically unless [WithIdempotencyKey] is supplied.

```go
func (s *WorkflowsService) Dependencies(ctx context.Context, workflowID string, opts ListOptions) (*DependencyList, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `opts ListOptions`
- **Retornos:** `*DependencyList`, `*Response`, `error`

Dependencies returns a page of dependencies for a workflow.

```go
func (s *WorkflowsService) Get(ctx context.Context, workflowID string, excludePinnedData *bool) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `excludePinnedData *bool`
- **Retornos:** `*Workflow`, `*Response`, `error`

Get retrieves a workflow by ID. When excludePinnedData is non-nil and true,
pinned node data is omitted from the response.

```go
func (s *WorkflowsService) GetDeprecatedVersion(ctx context.Context, workflowID, versionID string) (*WorkflowVersion, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `versionID string`
- **Retornos:** `*WorkflowVersion`, `*Response`, `error`

GetDeprecatedVersion retrieves a specific workflow version using the legacy
/workflows/{workflowId}/{workflowVersionId} route. Prefer
[WorkflowsService.GetVersion].

```go
func (s *WorkflowsService) GetTags(ctx context.Context, workflowID string) ([]Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`
- **Retornos:** `[]Tag`, `*Response`, `error`

GetTags returns all tags attached to a workflow.

```go
func (s *WorkflowsService) GetTestRun(ctx context.Context, workflowID, runID string) (*WorkflowTestRun, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `runID string`
- **Retornos:** `*WorkflowTestRun`, `*Response`, `error`

GetTestRun retrieves details of a single evaluation test run.

```go
func (s *WorkflowsService) GetVersion(ctx context.Context, workflowID, versionID string) (*WorkflowVersion, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `versionID string`
- **Retornos:** `*WorkflowVersion`, `*Response`, `error`

GetVersion retrieves a specific workflow version using the canonical
/workflows/{workflowId}/versions/{workflowVersionId} route.

```go
func (s *WorkflowsService) History(ctx context.Context, workflowID string, opts ListOptions) (Page[WorkflowVersion], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `opts ListOptions`
- **Retornos:** `Page[WorkflowVersion]`, `*Response`, `error`

History returns a page of version history entries for a workflow.

```go
func (s *WorkflowsService) List(ctx context.Context, opts WorkflowListOptions) (Page[Workflow], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `opts WorkflowListOptions`
- **Retornos:** `Page[Workflow]`, `*Response`, `error`

List returns a single page of workflows matching opts.

```go
func (s *WorkflowsService) ListTestCases(ctx context.Context, workflowID, runID string, opts ListOptions) (Page[WorkflowTestCase], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `runID string`, `opts ListOptions`
- **Retornos:** `Page[WorkflowTestCase]`, `*Response`, `error`

ListTestCases returns a page of test case results for an evaluation test run.

```go
func (s *WorkflowsService) ListTestRuns(ctx context.Context, workflowID string, opts WorkflowTestRunsListOptions) (Page[WorkflowTestRun], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `opts WorkflowTestRunsListOptions`
- **Retornos:** `Page[WorkflowTestRun]`, `*Response`, `error`

ListTestRuns returns a page of evaluation test runs for a workflow.

```go
func (s *WorkflowsService) PublicationStatus(ctx context.Context, workflowID string) (*WorkflowPublicationStatus, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`
- **Retornos:** `*WorkflowPublicationStatus`, `*Response`, `error`

PublicationStatus retrieves the publication status and trigger activation
state of a workflow. Available in n8n v3+.

```go
func (s *WorkflowsService) Publish(ctx context.Context, workflowID string, in *WorkflowPublishRequest, opts ...CallOption) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `in *WorkflowPublishRequest`, `opts ...CallOption`
- **Retornos:** `*Workflow`, `*Response`, `error`

Publish publishes a workflow and activates its triggers (standard in n8n
v2.x and v3.x). Because publishing activates triggers that may execute
workflows, it is never retried automatically unless [WithIdempotencyKey] is
supplied.

```go
func (s *WorkflowsService) Transfer(ctx context.Context, workflowID string, in TransferRequest, opts ...CallOption) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `in TransferRequest`, `opts ...CallOption`
- **Retornos:** `*Response`, `error`

Transfer transfers a workflow to another project. Requires a paid n8n
Enterprise license.

```go
func (s *WorkflowsService) Unarchive(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `opts ...CallOption`
- **Retornos:** `*Workflow`, `*Response`, `error`

Unarchive unarchives a workflow.

```go
func (s *WorkflowsService) Unpublish(ctx context.Context, workflowID string, opts ...CallOption) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `opts ...CallOption`
- **Retornos:** `*Workflow`, `*Response`, `error`

Unpublish unpublishes a workflow and stops its triggers (standard in n8n
v2.x and v3.x).

```go
func (s *WorkflowsService) Update(ctx context.Context, workflowID string, in Workflow, opts ...CallOption) (*Workflow, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `in Workflow`, `opts ...CallOption`
- **Retornos:** `*Workflow`, `*Response`, `error`

Update replaces an existing workflow definition. Read-only fields, ProjectID,
and root [Workflow.Extra] are omitted to satisfy the OpenAPI write schema,
while unknown fields in [WorkflowNode.Extra] and [WorkflowSettings.Extra] are
sent back so a Get-modify-Update cycle preserves node and setting data.

```go
func (s *WorkflowsService) UpdateTags(ctx context.Context, workflowID string, tags []TagRef, opts ...CallOption) ([]Tag, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowID string`, `tags []TagRef`, `opts ...CallOption`
- **Retornos:** `[]Tag`, `*Response`, `error`

UpdateTags replaces the tags attached to a workflow.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/n8n/examples/basic"
```

Command basic demonstrates creating an n8n [n8n.Client] from environment
variables and managing workflows.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/n8n/examples/webhook"
```

Command webhook demonstrates triggering a production n8n Webhook node with
per-call Header Auth without sending the Public API key.

## Pacote `n8ntest`

```go
import "github.com/promovaweb/go-sdk/connectors/n8n/n8ntest"
```

Package n8ntest provides an in-memory fake n8n HTTP server backed by
[net/http/httptest] for testing applications built on
github.com/promovaweb/go-sdk/connectors/n8n without network access or live credentials.

### Funções

```go
func WriteErrors(w http.ResponseWriter, status int, items ...n8n.ErrorItem)
```

- **Parâmetros:** `w http.ResponseWriter`, `status int`, `items ...n8n.ErrorItem`

WriteErrors writes a JSON multi-error response with HTTP status and items
compatible with [*n8n.APIError.Errors].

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
func WithAPIKey(key n8n.Secret) Option
```

- **Parâmetros:** `key n8n.Secret`
- **Retornos:** `Option`

WithAPIKey configures [Server] to require "X-N8N-API-KEY: <key>" on built-in
Public API routes and configures [Server.Client] with the same key.

```go
func WithBasePath(prefix string) Option
```

- **Parâmetros:** `prefix string`
- **Retornos:** `Option`

WithBasePath sets an optional reverse-proxy subpath (for example, "/n8n")
mounted ahead of /api/v1 and /webhook.

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used by [Server] for workflow timestamps.

```go
func WithRateLimit(limit, remaining int, reset time.Duration) Option
```

- **Parâmetros:** `limit int`, `remaining int`, `reset time.Duration`
- **Retornos:** `Option`

WithRateLimit configures [Server] to attach RateLimit-Limit,
RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.

```go
func WithWorkflows(workflows ...n8n.Workflow) Option
```

- **Parâmetros:** `workflows ...n8n.Workflow`
- **Retornos:** `Option`

WithWorkflows seeds the fake [Server] with initial [n8n.Workflow] records.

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
	// basePath is the optional subpath prefix (for example, "/n8n").
	basePath string
	// apiKey is the optional X-N8N-API-KEY required on /api/v1 routes.
	apiKey n8n.Secret
	// now supplies timestamps for in-memory workflow mutations.
	now func() time.Time
	// rateLimit, when Present, is written as RateLimit-* headers on built-in responses.
	rateLimit n8n.RateLimit
	// reqSeq generates unique X-Request-Id values for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, requests, workflows, idempotency, and nextWFID.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// workflows maps workflow ID to the stored [n8n.Workflow].
	workflows map[string]n8n.Workflow
	// idempotency maps Idempotency-Key values to previously created workflow IDs.
	idempotency map[string]string
	// nextWFID is the monotonic counter used to assign generated workflow IDs.
	nextWFID int
}
```

Server is an in-memory fake n8n instance backed by [httptest.Server].
All methods are safe for concurrent use.

**Construtores:**

```go
func NewServer(t testing.TB, opts ...Option) *Server
```

- **Parâmetros:** `t testing.TB`, `opts ...Option`
- **Retornos:** `*Server`

NewServer starts a local fake n8n [Server] and registers [Server.Close] with
t.Cleanup.

**Métodos:**

```go
func (s *Server) AddWorkflow(wf n8n.Workflow)
```

- **Parâmetros:** `wf n8n.Workflow`

AddWorkflow inserts or replaces wf in the in-memory workflow store.

```go
func (s *Server) Client(opts ...n8n.Option) *n8n.Client
```

- **Parâmetros:** `opts ...n8n.Option`
- **Retornos:** `*n8n.Client`

Client constructs an [*n8n.Client] pointed at this [Server] with retries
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

URL returns the base URL of the fake n8n instance including any configured
subpath (for example, "http://127.0.0.1:12345" or "http://127.0.0.1:12345/n8n").

```go
func (s *Server) Workflow(id string) (n8n.Workflow, bool)
```

- **Parâmetros:** `id string`
- **Retornos:** `n8n.Workflow`, `bool`

Workflow looks up a workflow by id in the in-memory store.

