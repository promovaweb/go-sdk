# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/supabase`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 4 pacote(s), 364 tipo(s), 39 função(ões), 401 método(s), 1 constante(s), 10 variável(is)

## Pacote `supabase`

```go
import "github.com/promovaweb/go-sdk/connectors/supabase"
```

Package supabase is a Go SDK for the Supabase Management API,
Supabase Queues (pgmq_public via PostgREST), and Edge Functions invocation.
It uses only the Go standard library.

For project Data APIs (PostgREST tables, Auth, and Storage), use the official
github.com/supabase/supabase-go SDK (currently in public alpha).

# Isolated Clients

Credentials are strictly isolated by API surface:

  - [ManagementClient] calls https://api.supabase.com/v1 using an account
    Personal Access Token ([WithAccessToken]) or OAuth 2.0 ([WithAuth]).
  - [QueuesClient] calls /rest/v1/rpc/* in the pgmq_public schema on a
    project URL (Cloud or self-hosted) using a project API key ([WithAPIKey])
    sent only in the apikey header, plus an optional user JWT ([WithUserToken]).
  - [FunctionsClient] invokes /functions/v1/{slug} on a project URL (Cloud or
    self-hosted) using [WithAPIKey] and optional [WithUserToken].

# Safety Defaults

Sensitive values are wrapped in [Secret] so formatting, logging, and local
JSON marshaling always emit "[REDACTED]". Write and side-effecting operations
never retry automatically and never follow redirects. Rate limits are parsed
from both RateLimit-* and X-RateLimit-* response headers.

### Constantes

- `Version` = `"0.2.0"`: Version is the semantic version of this package.

### Variáveis e Erros

- `ErrBadRequest`: ErrBadRequest matches HTTP 400 Bad Request responses.
- `ErrConflict`: ErrConflict matches HTTP 409 Conflict responses.
- `ErrForbidden`: ErrForbidden matches HTTP 403 Forbidden responses.
- `ErrMissingCredentials`: ErrMissingCredentials is returned by environment-based client constructors
- `ErrNotFound`: ErrNotFound matches HTTP 404 Not Found responses.
- `ErrRateLimited`: ErrRateLimited matches HTTP 429 Too Many Requests responses.
- `ErrResponseTooLarge`: ErrResponseTooLarge is returned when a response body exceeds the configured
- `ErrServer`: ErrServer matches HTTP 5xx server error responses.
- `ErrUnauthorized`: ErrUnauthorized matches HTTP 401 Unauthorized responses.
- `ErrWriteResponseUnreadable`: ErrWriteResponseUnreadable is returned when a write or side-effecting

### Funções

```go
func PopQueueMessage[T any](ctx context.Context, q *QueuesClient, queueName string) (*QueueMessage[T], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `q *QueuesClient`, `queueName string`
- **Retornos:** `*QueueMessage[T]`, `*Response`, `error`

PopQueueMessage reads and immediately deletes the next available typed
message from queueName via POST /rest/v1/rpc/pop (at-most-once delivery). It
returns (nil, resp, nil) when the queue is empty.

Warning: PopQueueMessage permanently removes the message on read and is never
retried automatically.

```go
func ReadQueueMessages[T any](ctx context.Context, q *QueuesClient, queueName string, vtSeconds int, qty int) ([]QueueMessage[T], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `q *QueuesClient`, `queueName string`, `vtSeconds int`, `qty int`
- **Retornos:** `[]QueueMessage[T]`, `*Response`, `error`

ReadQueueMessages reads up to qty typed messages from queueName via
POST /rest/v1/rpc/read, hiding them from other consumers for vtSeconds
seconds (visibility timeout).

ReadQueueMessages is never retried automatically because each call hides
messages and increments read_ct. If a worker fails to call Archive or Delete
before vtSeconds elapses, the message becomes visible again (at-least-once
delivery).

```go
func SendQueueBatch[T any](ctx context.Context, q *QueuesClient, queueName string, messages []T, sleepSeconds int) ([]int64, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `q *QueuesClient`, `queueName string`, `messages []T`, `sleepSeconds int`
- **Retornos:** `[]int64`, `*Response`, `error`

SendQueueBatch enqueues a batch of typed messages of type T into queueName
via POST /rest/v1/rpc/send_batch and returns their assigned message IDs.

SendQueueBatch is never retried automatically after failure because retrying
could enqueue duplicate messages.

```go
func SendQueueMessage[T any](ctx context.Context, q *QueuesClient, queueName string, message T, sleepSeconds int) (int64, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `q *QueuesClient`, `queueName string`, `message T`, `sleepSeconds int`
- **Retornos:** `int64`, `*Response`, `error`

SendQueueMessage enqueues a typed message of type T into queueName via
POST /rest/v1/rpc/send and returns the assigned message ID.

SendQueueMessage is never retried automatically after failure because
retrying could enqueue duplicate messages.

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
	// Details holds additional error detail returned by PostgREST or Supabase
	// RPC endpoints, if any.
	Details string
	// Hint holds an actionable hint returned by PostgREST or Supabase RPC
	// endpoints, if any.
	Hint string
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

APIError represents an HTTP error response returned by the Supabase API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Code` (`string`): Code is the machine-readable error code parsed from the response body, if
- `Message` (`string`): Message is the human-readable error message parsed from the response body,
- `Details` (`string`): Details holds additional error detail returned by PostgREST or Supabase
- `Hint` (`string`): Hint holds an actionable hint returned by PostgREST or Supabase RPC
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

#### `type APIKeyResponse` (struct)

```go
type APIKeyResponse struct {
	// APIKey corresponds to the "api_key" API field.
	APIKey Secret `json:"api_key,omitzero"`
	// Description corresponds to the "description" API field.
	Description string `json:"description,omitempty"`
	// Hash corresponds to the "hash" API field.
	Hash string `json:"hash,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id,omitempty"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Prefix corresponds to the "prefix" API field.
	Prefix string `json:"prefix,omitempty"`
	// SecretJWTTemplate corresponds to the "secret_jwt_template" API field.
	SecretJWTTemplate map[string]json.RawMessage `json:"secret_jwt_template,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

APIKeyResponse represents the ApiKeyResponse_Output payload in the Supabase Management API.

**Campos:**

- `APIKey` (`Secret`) — tag ``json:"api_key,omitzero"``: APIKey corresponds to the "api_key" API field.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description corresponds to the "description" API field.
- `Hash` (`string`) — tag ``json:"hash,omitempty"``: Hash corresponds to the "hash" API field.
- `ID` (`string`) — tag ``json:"id,omitempty"``: ID corresponds to the "id" API field.
- `InsertedAt` (`string`) — tag ``json:"inserted_at,omitempty"``: InsertedAt corresponds to the "inserted_at" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Prefix` (`string`) — tag ``json:"prefix,omitempty"``: Prefix corresponds to the "prefix" API field.
- `SecretJWTTemplate` (`map[string]json.RawMessage`) — tag ``json:"secret_jwt_template,omitempty"``: SecretJWTTemplate corresponds to the "secret_jwt_template" API field.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type corresponds to the "type" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x APIKeyResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes APIKeyResponse merged with any unknown fields preserved in Extra.

```go
func (x *APIKeyResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes APIKeyResponse while preserving unknown fields in Extra.

#### `type AcceptInviteExternalUserJITAccessBody` (struct)

```go
type AcceptInviteExternalUserJITAccessBody struct {
	// Email corresponds to the "email" API field.
	Email string `json:"email"`
	// Token corresponds to the "token" API field.
	Token Secret `json:"token"`
}
```

AcceptInviteExternalUserJITAccessBody represents the AcceptInviteExternalUserJitAccessBody payload in the Supabase Management API.

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email corresponds to the "email" API field.
- `Token` (`Secret`) — tag ``json:"token"``: Token corresponds to the "token" API field.

#### `type ActionRun` (struct)

```go
type ActionRun struct {
	// BranchID corresponds to the "branch_id" API field.
	BranchID string `json:"branch_id"`
	// CheckRunID corresponds to the "check_run_id" API field.
	CheckRunID float64 `json:"check_run_id,omitempty"`
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// GitConfig corresponds to the "git_config" API field.
	GitConfig json.RawMessage `json:"git_config,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// RunSteps corresponds to the "run_steps" API field.
	RunSteps []ActionRunRunStepsItem `json:"run_steps"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Workdir corresponds to the "workdir" API field.
	Workdir string `json:"workdir,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ActionRun represents the ListActionRunResponse_Output payload in the Supabase Management API.

**Campos:**

- `BranchID` (`string`) — tag ``json:"branch_id"``: BranchID corresponds to the "branch_id" API field.
- `CheckRunID` (`float64`) — tag ``json:"check_run_id,omitempty"``: CheckRunID corresponds to the "check_run_id" API field.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `GitConfig` (`json.RawMessage`) — tag ``json:"git_config,omitempty"``: GitConfig corresponds to the "git_config" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `RunSteps` (`[]ActionRunRunStepsItem`) — tag ``json:"run_steps"``: RunSteps corresponds to the "run_steps" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `Workdir` (`string`) — tag ``json:"workdir,omitempty"``: Workdir corresponds to the "workdir" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ActionRun) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ActionRun merged with any unknown fields preserved in Extra.

```go
func (x *ActionRun) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ActionRun while preserving unknown fields in Extra.

#### `type ActionRunAPIError` (struct)

```go
type ActionRunAPIError struct {
	// Method corresponds to the "method" API field.
	Method string `json:"method"`
	// Path corresponds to the "path" API field.
	Path string `json:"path"`
	// StatusCode is hTTP status code of the response, or 0 if the request timed out.
	StatusCode int64 `json:"status_code"`
	// Step corresponds to the "step" API field.
	Step string `json:"step"`
}
```

ActionRunAPIError represents the ActionRunApiError payload in the Supabase Management API.

**Campos:**

- `Method` (`string`) — tag ``json:"method"``: Method corresponds to the "method" API field.
- `Path` (`string`) — tag ``json:"path"``: Path corresponds to the "path" API field.
- `StatusCode` (`int64`) — tag ``json:"status_code"``: StatusCode is hTTP status code of the response, or 0 if the request timed out.
- `Step` (`string`) — tag ``json:"step"``: Step corresponds to the "step" API field.

#### `type ActionRunResponse` (struct)

```go
type ActionRunResponse struct {
	// BranchID corresponds to the "branch_id" API field.
	BranchID string `json:"branch_id"`
	// CheckRunID corresponds to the "check_run_id" API field.
	CheckRunID float64 `json:"check_run_id,omitempty"`
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// GitConfig corresponds to the "git_config" API field.
	GitConfig json.RawMessage `json:"git_config,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// RunSteps corresponds to the "run_steps" API field.
	RunSteps []ActionRunResponseRunStepsItem `json:"run_steps"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Workdir corresponds to the "workdir" API field.
	Workdir string `json:"workdir,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ActionRunResponse represents the ActionRunResponse_Output payload in the Supabase Management API.

**Campos:**

- `BranchID` (`string`) — tag ``json:"branch_id"``: BranchID corresponds to the "branch_id" API field.
- `CheckRunID` (`float64`) — tag ``json:"check_run_id,omitempty"``: CheckRunID corresponds to the "check_run_id" API field.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `GitConfig` (`json.RawMessage`) — tag ``json:"git_config,omitempty"``: GitConfig corresponds to the "git_config" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `RunSteps` (`[]ActionRunResponseRunStepsItem`) — tag ``json:"run_steps"``: RunSteps corresponds to the "run_steps" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `Workdir` (`string`) — tag ``json:"workdir,omitempty"``: Workdir corresponds to the "workdir" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ActionRunResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ActionRunResponse merged with any unknown fields preserved in Extra.

```go
func (x *ActionRunResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ActionRunResponse while preserving unknown fields in Extra.

#### `type ActionRunResponseRunStepsItem` (struct)

```go
type ActionRunResponseRunStepsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
}
```

ActionRunResponseRunStepsItem represents the ActionRunResponse.run_stepsItem payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.

#### `type ActionRunRunStepsItem` (struct)

```go
type ActionRunRunStepsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
}
```

ActionRunRunStepsItem represents the ActionRun.run_stepsItem payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.

#### `type ActivateVanitySubdomainResponse` (struct)

```go
type ActivateVanitySubdomainResponse struct {
	// CustomDomain corresponds to the "custom_domain" API field.
	CustomDomain string `json:"custom_domain"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ActivateVanitySubdomainResponse represents the ActivateVanitySubdomainResponse_Output payload in the Supabase Management API.

**Campos:**

- `CustomDomain` (`string`) — tag ``json:"custom_domain"``: CustomDomain corresponds to the "custom_domain" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ActivateVanitySubdomainResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ActivateVanitySubdomainResponse merged with any unknown fields preserved in Extra.

```go
func (x *ActivateVanitySubdomainResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ActivateVanitySubdomainResponse while preserving unknown fields in Extra.

#### `type AdvisorsGetSecurityAdvisorsParams` (struct)

```go
type AdvisorsGetSecurityAdvisorsParams struct {
	// LintType sets the "lint_type" query parameter.
	LintType string
}
```

AdvisorsGetSecurityAdvisorsParams holds query parameters for [AdvisorsService.GetSecurityAdvisors].

**Campos:**

- `LintType` (`string`): LintType sets the "lint_type" query parameter.

#### `type AdvisorsService` (struct)

```go
type AdvisorsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

AdvisorsService provides Advisors operations on the Supabase Management API.

**Métodos:**

```go
func (s *AdvisorsService) GetPerformanceAdvisors(ctx context.Context, ref string) (*ProjectAdvisorsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*ProjectAdvisorsResponse`, `*Response`, `error`

GetPerformanceAdvisors calls GET /v1/projects/{ref}/advisors/performance: Gets project performance advisors..

```go
func (s *AdvisorsService) GetSecurityAdvisors(ctx context.Context, ref string, params *AdvisorsGetSecurityAdvisorsParams) (*ProjectAdvisorsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *AdvisorsGetSecurityAdvisorsParams`
- **Retornos:** `*ProjectAdvisorsResponse`, `*Response`, `error`

GetSecurityAdvisors calls GET /v1/projects/{ref}/advisors/security: Gets project security advisors..

#### `type AnalyticsError` (struct)

```go
type AnalyticsError struct {
	// Text is populated when the API returns a plain string error.
	Text string `json:"-"`
	// Code is the numeric status or error code when the API returns an object.
	Code float64 `json:"code,omitempty"`
	// Message is the summary error message when the API returns an object.
	Message string `json:"message,omitempty"`
	// Status is the backend error status string when the API returns an object.
	Status string `json:"status,omitempty"`
	// Errors lists individual backend error entries when the API returns an object.
	Errors []AnalyticsErrorEntry `json:"errors,omitempty"`
	// Raw preserves the original JSON value.
	Raw json.RawMessage `json:"-"`
}
```

AnalyticsError represents the polymorphic "error" field returned by Supabase
Analytics endpoints, which can arrive as JSON null, a plain string, or a
structured object containing code, message, status, and errors.

**Campos:**

- `Text` (`string`) — tag ``json:"-"``: Text is populated when the API returns a plain string error.
- `Code` (`float64`) — tag ``json:"code,omitempty"``: Code is the numeric status or error code when the API returns an object.
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is the summary error message when the API returns an object.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status is the backend error status string when the API returns an object.
- `Errors` (`[]AnalyticsErrorEntry`) — tag ``json:"errors,omitempty"``: Errors lists individual backend error entries when the API returns an object.
- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw preserves the original JSON value.

**Métodos:**

```go
func (e AnalyticsError) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes e back to its JSON string, object, or null representation.

```go
func (e *AnalyticsError) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes null, a JSON string, or a structured error object.

#### `type AnalyticsErrorEntry` (struct)

```go
type AnalyticsErrorEntry struct {
	// Domain is the error domain reported by the analytics backend.
	Domain string `json:"domain,omitempty"`
	// Location identifies the field or parameter where the error occurred.
	Location string `json:"location,omitempty"`
	// LocationType describes the kind of location (for example, "parameter").
	LocationType string `json:"locationType,omitempty"`
	// Message is the human-readable error message.
	Message string `json:"message,omitempty"`
	// Reason is the machine-readable error reason.
	Reason string `json:"reason,omitempty"`
}
```

AnalyticsErrorEntry describes a single sub-error inside [AnalyticsError].

**Campos:**

- `Domain` (`string`) — tag ``json:"domain,omitempty"``: Domain is the error domain reported by the analytics backend.
- `Location` (`string`) — tag ``json:"location,omitempty"``: Location identifies the field or parameter where the error occurred.
- `LocationType` (`string`) — tag ``json:"locationType,omitempty"``: LocationType describes the kind of location (for example, "parameter").
- `Message` (`string`) — tag ``json:"message,omitempty"``: Message is the human-readable error message.
- `Reason` (`string`) — tag ``json:"reason,omitempty"``: Reason is the machine-readable error reason.

#### `type AnalyticsGetProjectFunctionCombinedStatsParams` (struct)

```go
type AnalyticsGetProjectFunctionCombinedStatsParams struct {
	// Interval sets the "interval" query parameter.
	Interval string
	// FunctionID sets the "function_id" query parameter.
	FunctionID string
}
```

AnalyticsGetProjectFunctionCombinedStatsParams holds query parameters for [AnalyticsService.GetProjectFunctionCombinedStats].

**Campos:**

- `Interval` (`string`): Interval sets the "interval" query parameter.
- `FunctionID` (`string`): FunctionID sets the "function_id" query parameter.

#### `type AnalyticsGetProjectLogsParams` (struct)

```go
type AnalyticsGetProjectLogsParams struct {
	// SQL sets the "sql" query parameter: Custom SQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
	SQL string
	// Lql sets the "lql" query parameter: Custom LQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
	Lql string
	// IsoTimestampStart sets the "iso_timestamp_start" query parameter.
	IsoTimestampStart string
	// IsoTimestampEnd sets the "iso_timestamp_end" query parameter.
	IsoTimestampEnd string
}
```

AnalyticsGetProjectLogsParams holds query parameters for [AnalyticsService.GetProjectLogs].

**Campos:**

- `SQL` (`string`): SQL sets the "sql" query parameter: Custom SQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
- `Lql` (`string`): Lql sets the "lql" query parameter: Custom LQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
- `IsoTimestampStart` (`string`): IsoTimestampStart sets the "iso_timestamp_start" query parameter.
- `IsoTimestampEnd` (`string`): IsoTimestampEnd sets the "iso_timestamp_end" query parameter.

#### `type AnalyticsGetProjectUsageAPICountParams` (struct)

```go
type AnalyticsGetProjectUsageAPICountParams struct {
	// Interval sets the "interval" query parameter.
	Interval string
}
```

AnalyticsGetProjectUsageAPICountParams holds query parameters for [AnalyticsService.GetProjectUsageAPICount].

**Campos:**

- `Interval` (`string`): Interval sets the "interval" query parameter.

#### `type AnalyticsResponse` (struct)

```go
type AnalyticsResponse struct {
	// Error corresponds to the "error" API field.
	Error *AnalyticsError `json:"error,omitempty"`
	// Result corresponds to the "result" API field.
	Result []json.RawMessage `json:"result,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AnalyticsResponse represents the AnalyticsResponse_Output payload in the Supabase Management API.

**Campos:**

- `Error` (`*AnalyticsError`) — tag ``json:"error,omitempty"``: Error corresponds to the "error" API field.
- `Result` (`[]json.RawMessage`) — tag ``json:"result,omitempty"``: Result corresponds to the "result" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x AnalyticsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AnalyticsResponse merged with any unknown fields preserved in Extra.

```go
func (x *AnalyticsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AnalyticsResponse while preserving unknown fields in Extra.

#### `type AnalyticsScrapeProjectMetricsLegacyParams` (struct)

```go
type AnalyticsScrapeProjectMetricsLegacyParams struct {
	// InstanceID sets the "instance_id" query parameter: Identifier of the instance to scrape, either the project ref/primary database identifier or a read replica identifier. Defaults to the project ref.
	InstanceID string
}
```

AnalyticsScrapeProjectMetricsLegacyParams holds query parameters for [AnalyticsService.ScrapeProjectMetricsLegacy].

**Campos:**

- `InstanceID` (`string`): InstanceID sets the "instance_id" query parameter: Identifier of the instance to scrape, either the project ref/primary database identifier or a read replica identifier. Defaults to the project ref.

#### `type AnalyticsScrapeProjectMetricsParams` (struct)

```go
type AnalyticsScrapeProjectMetricsParams struct {
	// InstanceID sets the "instance_id" query parameter: Identifier of the instance to scrape, either the project ref/primary database identifier or a read replica identifier. Defaults to the project ref.
	InstanceID string
}
```

AnalyticsScrapeProjectMetricsParams holds query parameters for [AnalyticsService.ScrapeProjectMetrics].

**Campos:**

- `InstanceID` (`string`): InstanceID sets the "instance_id" query parameter: Identifier of the instance to scrape, either the project ref/primary database identifier or a read replica identifier. Defaults to the project ref.

#### `type AnalyticsService` (struct)

```go
type AnalyticsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

AnalyticsService provides Analytics operations on the Supabase Management API.

**Métodos:**

```go
func (s *AnalyticsService) GetProjectFunctionCombinedStats(ctx context.Context, ref string, params *AnalyticsGetProjectFunctionCombinedStatsParams) (*AnalyticsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *AnalyticsGetProjectFunctionCombinedStatsParams`
- **Retornos:** `*AnalyticsResponse`, `*Response`, `error`

GetProjectFunctionCombinedStats calls GET /v1/projects/{ref}/analytics/endpoints/functions.combined-stats: Gets a project's function combined statistics.

```go
func (s *AnalyticsService) GetProjectLogs(ctx context.Context, ref string, params *AnalyticsGetProjectLogsParams) (*AnalyticsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *AnalyticsGetProjectLogsParams`
- **Retornos:** `*AnalyticsResponse`, `*Response`, `error`

GetProjectLogs calls GET /v1/projects/{ref}/analytics/endpoints/logs: Gets all project's logs in a single log stream.

```go
func (s *AnalyticsService) GetProjectLogsAll(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

GetProjectLogsAll calls GET /v1/projects/{ref}/analytics/endpoints/logs.all: Gets project's logs.

```go
func (s *AnalyticsService) GetProjectUsageAPICount(ctx context.Context, ref string, params *AnalyticsGetProjectUsageAPICountParams) (*GetUsageAPICountResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *AnalyticsGetProjectUsageAPICountParams`
- **Retornos:** `*GetUsageAPICountResponse`, `*Response`, `error`

GetProjectUsageAPICount calls GET /v1/projects/{ref}/analytics/endpoints/usage.api-counts: Gets project's usage api counts.

```go
func (s *AnalyticsService) GetProjectUsageRequestCount(ctx context.Context, ref string) (*GetUsageAPIRequestsCountResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*GetUsageAPIRequestsCountResponse`, `*Response`, `error`

GetProjectUsageRequestCount calls GET /v1/projects/{ref}/analytics/endpoints/usage.api-requests-count: Gets project's usage api requests count.

```go
func (s *AnalyticsService) PostProjectLogs(ctx context.Context, ref string, body PostProjectLogsBody) (*AnalyticsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body PostProjectLogsBody`
- **Retornos:** `*AnalyticsResponse`, `*Response`, `error`

PostProjectLogs calls POST /v1/projects/{ref}/analytics/endpoints/logs: Gets all project's logs in a single log stream.

```go
func (s *AnalyticsService) ScrapeProjectMetrics(ctx context.Context, ref string, params *AnalyticsScrapeProjectMetricsParams) (string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *AnalyticsScrapeProjectMetricsParams`
- **Retornos:** `string`, `*Response`, `error`

ScrapeProjectMetrics calls GET /v1/projects/{ref}/analytics/metrics: Scrape a project's metrics.

```go
func (s *AnalyticsService) ScrapeProjectMetricsLegacy(ctx context.Context, ref string, params *AnalyticsScrapeProjectMetricsLegacyParams) (string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *AnalyticsScrapeProjectMetricsLegacyParams`
- **Retornos:** `string`, `*Response`, `error`

ScrapeProjectMetricsLegacy calls GET /v1/projects/{ref}/analytics/endpoints/metrics: Scrape a project's metrics (deprecated path).

#### `type ApplyProjectAddonBody` (struct)

```go
type ApplyProjectAddonBody struct {
	// AddonType corresponds to the "addon_type" API field.
	AddonType string `json:"addon_type"`
	// AddonVariant corresponds to the "addon_variant" API field.
	AddonVariant json.RawMessage `json:"addon_variant"`
}
```

ApplyProjectAddonBody represents the ApplyProjectAddonBody payload in the Supabase Management API.

**Campos:**

- `AddonType` (`string`) — tag ``json:"addon_type"``: AddonType corresponds to the "addon_type" API field.
- `AddonVariant` (`json.RawMessage`) — tag ``json:"addon_variant"``: AddonVariant corresponds to the "addon_variant" API field.

#### `type AuthConfigResponse` (struct)

```go
type AuthConfigResponse struct {
	// APIMaxRequestDuration corresponds to the "api_max_request_duration" API field.
	APIMaxRequestDuration int64 `json:"api_max_request_duration,omitempty"`
	// CustomOAUTHEnabled corresponds to the "custom_oauth_enabled" API field.
	CustomOAUTHEnabled bool `json:"custom_oauth_enabled"`
	// CustomOAUTHMaxProviders corresponds to the "custom_oauth_max_providers" API field.
	CustomOAUTHMaxProviders int64 `json:"custom_oauth_max_providers"`
	// DBMaxPoolSize corresponds to the "db_max_pool_size" API field.
	DBMaxPoolSize int64 `json:"db_max_pool_size,omitempty"`
	// DBMaxPoolSizeUnit corresponds to the "db_max_pool_size_unit" API field.
	DBMaxPoolSizeUnit string `json:"db_max_pool_size_unit,omitempty"`
	// DisableSignup corresponds to the "disable_signup" API field.
	DisableSignup bool `json:"disable_signup,omitempty"`
	// ExternalAnonymousUsersEnabled corresponds to the "external_anonymous_users_enabled" API field.
	ExternalAnonymousUsersEnabled bool `json:"external_anonymous_users_enabled,omitempty"`
	// ExternalAppleAdditionalClientIDS corresponds to the "external_apple_additional_client_ids" API field.
	ExternalAppleAdditionalClientIDS string `json:"external_apple_additional_client_ids,omitempty"`
	// ExternalAppleClientID corresponds to the "external_apple_client_id" API field.
	ExternalAppleClientID string `json:"external_apple_client_id,omitempty"`
	// ExternalAppleEmailOptional corresponds to the "external_apple_email_optional" API field.
	ExternalAppleEmailOptional bool `json:"external_apple_email_optional,omitempty"`
	// ExternalAppleEnabled corresponds to the "external_apple_enabled" API field.
	ExternalAppleEnabled bool `json:"external_apple_enabled,omitempty"`
	// ExternalAppleSecret corresponds to the "external_apple_secret" API field.
	ExternalAppleSecret Secret `json:"external_apple_secret,omitzero"`
	// ExternalAzureClientID corresponds to the "external_azure_client_id" API field.
	ExternalAzureClientID string `json:"external_azure_client_id,omitempty"`
	// ExternalAzureEmailOptional corresponds to the "external_azure_email_optional" API field.
	ExternalAzureEmailOptional bool `json:"external_azure_email_optional,omitempty"`
	// ExternalAzureEnabled corresponds to the "external_azure_enabled" API field.
	ExternalAzureEnabled bool `json:"external_azure_enabled,omitempty"`
	// ExternalAzureSecret corresponds to the "external_azure_secret" API field.
	ExternalAzureSecret Secret `json:"external_azure_secret,omitzero"`
	// ExternalAzureURL corresponds to the "external_azure_url" API field.
	ExternalAzureURL string `json:"external_azure_url,omitempty"`
	// ExternalBitbucketClientID corresponds to the "external_bitbucket_client_id" API field.
	ExternalBitbucketClientID string `json:"external_bitbucket_client_id,omitempty"`
	// ExternalBitbucketEmailOptional corresponds to the "external_bitbucket_email_optional" API field.
	ExternalBitbucketEmailOptional bool `json:"external_bitbucket_email_optional,omitempty"`
	// ExternalBitbucketEnabled corresponds to the "external_bitbucket_enabled" API field.
	ExternalBitbucketEnabled bool `json:"external_bitbucket_enabled,omitempty"`
	// ExternalBitbucketSecret corresponds to the "external_bitbucket_secret" API field.
	ExternalBitbucketSecret Secret `json:"external_bitbucket_secret,omitzero"`
	// ExternalDiscordClientID corresponds to the "external_discord_client_id" API field.
	ExternalDiscordClientID string `json:"external_discord_client_id,omitempty"`
	// ExternalDiscordEmailOptional corresponds to the "external_discord_email_optional" API field.
	ExternalDiscordEmailOptional bool `json:"external_discord_email_optional,omitempty"`
	// ExternalDiscordEnabled corresponds to the "external_discord_enabled" API field.
	ExternalDiscordEnabled bool `json:"external_discord_enabled,omitempty"`
	// ExternalDiscordSecret corresponds to the "external_discord_secret" API field.
	ExternalDiscordSecret Secret `json:"external_discord_secret,omitzero"`
	// ExternalEmailEnabled corresponds to the "external_email_enabled" API field.
	ExternalEmailEnabled bool `json:"external_email_enabled,omitempty"`
	// ExternalEmailMagicLinkDisabled corresponds to the "external_email_magic_link_disabled" API field.
	ExternalEmailMagicLinkDisabled bool `json:"external_email_magic_link_disabled,omitempty"`
	// ExternalFacebookClientID corresponds to the "external_facebook_client_id" API field.
	ExternalFacebookClientID string `json:"external_facebook_client_id,omitempty"`
	// ExternalFacebookEmailOptional corresponds to the "external_facebook_email_optional" API field.
	ExternalFacebookEmailOptional bool `json:"external_facebook_email_optional,omitempty"`
	// ExternalFacebookEnabled corresponds to the "external_facebook_enabled" API field.
	ExternalFacebookEnabled bool `json:"external_facebook_enabled,omitempty"`
	// ExternalFacebookSecret corresponds to the "external_facebook_secret" API field.
	ExternalFacebookSecret Secret `json:"external_facebook_secret,omitzero"`
	// ExternalFigmaClientID corresponds to the "external_figma_client_id" API field.
	ExternalFigmaClientID string `json:"external_figma_client_id,omitempty"`
	// ExternalFigmaEmailOptional corresponds to the "external_figma_email_optional" API field.
	ExternalFigmaEmailOptional bool `json:"external_figma_email_optional,omitempty"`
	// ExternalFigmaEnabled corresponds to the "external_figma_enabled" API field.
	ExternalFigmaEnabled bool `json:"external_figma_enabled,omitempty"`
	// ExternalFigmaSecret corresponds to the "external_figma_secret" API field.
	ExternalFigmaSecret Secret `json:"external_figma_secret,omitzero"`
	// ExternalGithubClientID corresponds to the "external_github_client_id" API field.
	ExternalGithubClientID string `json:"external_github_client_id,omitempty"`
	// ExternalGithubEmailOptional corresponds to the "external_github_email_optional" API field.
	ExternalGithubEmailOptional bool `json:"external_github_email_optional,omitempty"`
	// ExternalGithubEnabled corresponds to the "external_github_enabled" API field.
	ExternalGithubEnabled bool `json:"external_github_enabled,omitempty"`
	// ExternalGithubSecret corresponds to the "external_github_secret" API field.
	ExternalGithubSecret Secret `json:"external_github_secret,omitzero"`
	// ExternalGitlabClientID corresponds to the "external_gitlab_client_id" API field.
	ExternalGitlabClientID string `json:"external_gitlab_client_id,omitempty"`
	// ExternalGitlabEmailOptional corresponds to the "external_gitlab_email_optional" API field.
	ExternalGitlabEmailOptional bool `json:"external_gitlab_email_optional,omitempty"`
	// ExternalGitlabEnabled corresponds to the "external_gitlab_enabled" API field.
	ExternalGitlabEnabled bool `json:"external_gitlab_enabled,omitempty"`
	// ExternalGitlabSecret corresponds to the "external_gitlab_secret" API field.
	ExternalGitlabSecret Secret `json:"external_gitlab_secret,omitzero"`
	// ExternalGitlabURL corresponds to the "external_gitlab_url" API field.
	ExternalGitlabURL string `json:"external_gitlab_url,omitempty"`
	// ExternalGoogleAdditionalClientIDS corresponds to the "external_google_additional_client_ids" API field.
	ExternalGoogleAdditionalClientIDS string `json:"external_google_additional_client_ids,omitempty"`
	// ExternalGoogleClientID corresponds to the "external_google_client_id" API field.
	ExternalGoogleClientID string `json:"external_google_client_id,omitempty"`
	// ExternalGoogleEmailOptional corresponds to the "external_google_email_optional" API field.
	ExternalGoogleEmailOptional bool `json:"external_google_email_optional,omitempty"`
	// ExternalGoogleEnabled corresponds to the "external_google_enabled" API field.
	ExternalGoogleEnabled bool `json:"external_google_enabled,omitempty"`
	// ExternalGoogleSecret corresponds to the "external_google_secret" API field.
	ExternalGoogleSecret Secret `json:"external_google_secret,omitzero"`
	// ExternalGoogleSkipNonceCheck corresponds to the "external_google_skip_nonce_check" API field.
	ExternalGoogleSkipNonceCheck bool `json:"external_google_skip_nonce_check,omitempty"`
	// ExternalKakaoClientID corresponds to the "external_kakao_client_id" API field.
	ExternalKakaoClientID string `json:"external_kakao_client_id,omitempty"`
	// ExternalKakaoEmailOptional corresponds to the "external_kakao_email_optional" API field.
	ExternalKakaoEmailOptional bool `json:"external_kakao_email_optional,omitempty"`
	// ExternalKakaoEnabled corresponds to the "external_kakao_enabled" API field.
	ExternalKakaoEnabled bool `json:"external_kakao_enabled,omitempty"`
	// ExternalKakaoSecret corresponds to the "external_kakao_secret" API field.
	ExternalKakaoSecret Secret `json:"external_kakao_secret,omitzero"`
	// ExternalKeycloakClientID corresponds to the "external_keycloak_client_id" API field.
	ExternalKeycloakClientID string `json:"external_keycloak_client_id,omitempty"`
	// ExternalKeycloakEmailOptional corresponds to the "external_keycloak_email_optional" API field.
	ExternalKeycloakEmailOptional bool `json:"external_keycloak_email_optional,omitempty"`
	// ExternalKeycloakEnabled corresponds to the "external_keycloak_enabled" API field.
	ExternalKeycloakEnabled bool `json:"external_keycloak_enabled,omitempty"`
	// ExternalKeycloakSecret corresponds to the "external_keycloak_secret" API field.
	ExternalKeycloakSecret Secret `json:"external_keycloak_secret,omitzero"`
	// ExternalKeycloakURL corresponds to the "external_keycloak_url" API field.
	ExternalKeycloakURL string `json:"external_keycloak_url,omitempty"`
	// ExternalLinkedinOIDCClientID corresponds to the "external_linkedin_oidc_client_id" API field.
	ExternalLinkedinOIDCClientID string `json:"external_linkedin_oidc_client_id,omitempty"`
	// ExternalLinkedinOIDCEmailOptional corresponds to the "external_linkedin_oidc_email_optional" API field.
	ExternalLinkedinOIDCEmailOptional bool `json:"external_linkedin_oidc_email_optional,omitempty"`
	// ExternalLinkedinOIDCEnabled corresponds to the "external_linkedin_oidc_enabled" API field.
	ExternalLinkedinOIDCEnabled bool `json:"external_linkedin_oidc_enabled,omitempty"`
	// ExternalLinkedinOIDCSecret corresponds to the "external_linkedin_oidc_secret" API field.
	ExternalLinkedinOIDCSecret Secret `json:"external_linkedin_oidc_secret,omitzero"`
	// ExternalNotionClientID corresponds to the "external_notion_client_id" API field.
	ExternalNotionClientID string `json:"external_notion_client_id,omitempty"`
	// ExternalNotionEmailOptional corresponds to the "external_notion_email_optional" API field.
	ExternalNotionEmailOptional bool `json:"external_notion_email_optional,omitempty"`
	// ExternalNotionEnabled corresponds to the "external_notion_enabled" API field.
	ExternalNotionEnabled bool `json:"external_notion_enabled,omitempty"`
	// ExternalNotionSecret corresponds to the "external_notion_secret" API field.
	ExternalNotionSecret Secret `json:"external_notion_secret,omitzero"`
	// ExternalPhoneEnabled corresponds to the "external_phone_enabled" API field.
	ExternalPhoneEnabled bool `json:"external_phone_enabled,omitempty"`
	// ExternalSlackClientID corresponds to the "external_slack_client_id" API field.
	ExternalSlackClientID string `json:"external_slack_client_id,omitempty"`
	// ExternalSlackEmailOptional corresponds to the "external_slack_email_optional" API field.
	ExternalSlackEmailOptional bool `json:"external_slack_email_optional,omitempty"`
	// ExternalSlackEnabled corresponds to the "external_slack_enabled" API field.
	ExternalSlackEnabled bool `json:"external_slack_enabled,omitempty"`
	// ExternalSlackOIDCClientID corresponds to the "external_slack_oidc_client_id" API field.
	ExternalSlackOIDCClientID string `json:"external_slack_oidc_client_id,omitempty"`
	// ExternalSlackOIDCEmailOptional corresponds to the "external_slack_oidc_email_optional" API field.
	ExternalSlackOIDCEmailOptional bool `json:"external_slack_oidc_email_optional,omitempty"`
	// ExternalSlackOIDCEnabled corresponds to the "external_slack_oidc_enabled" API field.
	ExternalSlackOIDCEnabled bool `json:"external_slack_oidc_enabled,omitempty"`
	// ExternalSlackOIDCSecret corresponds to the "external_slack_oidc_secret" API field.
	ExternalSlackOIDCSecret Secret `json:"external_slack_oidc_secret,omitzero"`
	// ExternalSlackSecret corresponds to the "external_slack_secret" API field.
	ExternalSlackSecret Secret `json:"external_slack_secret,omitzero"`
	// ExternalSpotifyClientID corresponds to the "external_spotify_client_id" API field.
	ExternalSpotifyClientID string `json:"external_spotify_client_id,omitempty"`
	// ExternalSpotifyEmailOptional corresponds to the "external_spotify_email_optional" API field.
	ExternalSpotifyEmailOptional bool `json:"external_spotify_email_optional,omitempty"`
	// ExternalSpotifyEnabled corresponds to the "external_spotify_enabled" API field.
	ExternalSpotifyEnabled bool `json:"external_spotify_enabled,omitempty"`
	// ExternalSpotifySecret corresponds to the "external_spotify_secret" API field.
	ExternalSpotifySecret Secret `json:"external_spotify_secret,omitzero"`
	// ExternalTwitchClientID corresponds to the "external_twitch_client_id" API field.
	ExternalTwitchClientID string `json:"external_twitch_client_id,omitempty"`
	// ExternalTwitchEmailOptional corresponds to the "external_twitch_email_optional" API field.
	ExternalTwitchEmailOptional bool `json:"external_twitch_email_optional,omitempty"`
	// ExternalTwitchEnabled corresponds to the "external_twitch_enabled" API field.
	ExternalTwitchEnabled bool `json:"external_twitch_enabled,omitempty"`
	// ExternalTwitchSecret corresponds to the "external_twitch_secret" API field.
	ExternalTwitchSecret Secret `json:"external_twitch_secret,omitzero"`
	// ExternalTwitterClientID corresponds to the "external_twitter_client_id" API field.
	ExternalTwitterClientID string `json:"external_twitter_client_id,omitempty"`
	// ExternalTwitterEmailOptional corresponds to the "external_twitter_email_optional" API field.
	ExternalTwitterEmailOptional bool `json:"external_twitter_email_optional,omitempty"`
	// ExternalTwitterEnabled corresponds to the "external_twitter_enabled" API field.
	ExternalTwitterEnabled bool `json:"external_twitter_enabled,omitempty"`
	// ExternalTwitterSecret corresponds to the "external_twitter_secret" API field.
	ExternalTwitterSecret Secret `json:"external_twitter_secret,omitzero"`
	// ExternalWeb3EthereumEnabled corresponds to the "external_web3_ethereum_enabled" API field.
	ExternalWeb3EthereumEnabled bool `json:"external_web3_ethereum_enabled,omitempty"`
	// ExternalWeb3SolanaEnabled corresponds to the "external_web3_solana_enabled" API field.
	ExternalWeb3SolanaEnabled bool `json:"external_web3_solana_enabled,omitempty"`
	// ExternalWorkosClientID corresponds to the "external_workos_client_id" API field.
	ExternalWorkosClientID string `json:"external_workos_client_id,omitempty"`
	// ExternalWorkosEnabled corresponds to the "external_workos_enabled" API field.
	ExternalWorkosEnabled bool `json:"external_workos_enabled,omitempty"`
	// ExternalWorkosSecret corresponds to the "external_workos_secret" API field.
	ExternalWorkosSecret Secret `json:"external_workos_secret,omitzero"`
	// ExternalWorkosURL corresponds to the "external_workos_url" API field.
	ExternalWorkosURL string `json:"external_workos_url,omitempty"`
	// ExternalXClientID corresponds to the "external_x_client_id" API field.
	ExternalXClientID string `json:"external_x_client_id,omitempty"`
	// ExternalXEmailOptional corresponds to the "external_x_email_optional" API field.
	ExternalXEmailOptional bool `json:"external_x_email_optional,omitempty"`
	// ExternalXEnabled corresponds to the "external_x_enabled" API field.
	ExternalXEnabled bool `json:"external_x_enabled,omitempty"`
	// ExternalXSecret corresponds to the "external_x_secret" API field.
	ExternalXSecret Secret `json:"external_x_secret,omitzero"`
	// ExternalZoomClientID corresponds to the "external_zoom_client_id" API field.
	ExternalZoomClientID string `json:"external_zoom_client_id,omitempty"`
	// ExternalZoomEmailOptional corresponds to the "external_zoom_email_optional" API field.
	ExternalZoomEmailOptional bool `json:"external_zoom_email_optional,omitempty"`
	// ExternalZoomEnabled corresponds to the "external_zoom_enabled" API field.
	ExternalZoomEnabled bool `json:"external_zoom_enabled,omitempty"`
	// ExternalZoomSecret corresponds to the "external_zoom_secret" API field.
	ExternalZoomSecret Secret `json:"external_zoom_secret,omitzero"`
	// HookAfterUserCreatedEnabled corresponds to the "hook_after_user_created_enabled" API field.
	HookAfterUserCreatedEnabled bool `json:"hook_after_user_created_enabled,omitempty"`
	// HookAfterUserCreatedSecrets corresponds to the "hook_after_user_created_secrets" API field.
	HookAfterUserCreatedSecrets Secret `json:"hook_after_user_created_secrets,omitzero"`
	// HookAfterUserCreatedURI corresponds to the "hook_after_user_created_uri" API field.
	HookAfterUserCreatedURI string `json:"hook_after_user_created_uri,omitempty"`
	// HookBeforeUserCreatedEnabled corresponds to the "hook_before_user_created_enabled" API field.
	HookBeforeUserCreatedEnabled bool `json:"hook_before_user_created_enabled,omitempty"`
	// HookBeforeUserCreatedSecrets corresponds to the "hook_before_user_created_secrets" API field.
	HookBeforeUserCreatedSecrets Secret `json:"hook_before_user_created_secrets,omitzero"`
	// HookBeforeUserCreatedURI corresponds to the "hook_before_user_created_uri" API field.
	HookBeforeUserCreatedURI string `json:"hook_before_user_created_uri,omitempty"`
	// HookCustomAccessTokenEnabled corresponds to the "hook_custom_access_token_enabled" API field.
	HookCustomAccessTokenEnabled bool `json:"hook_custom_access_token_enabled,omitempty"`
	// HookCustomAccessTokenSecrets corresponds to the "hook_custom_access_token_secrets" API field.
	HookCustomAccessTokenSecrets Secret `json:"hook_custom_access_token_secrets,omitzero"`
	// HookCustomAccessTokenURI corresponds to the "hook_custom_access_token_uri" API field.
	HookCustomAccessTokenURI string `json:"hook_custom_access_token_uri,omitempty"`
	// HookMFAVerificationAttemptEnabled corresponds to the "hook_mfa_verification_attempt_enabled" API field.
	HookMFAVerificationAttemptEnabled bool `json:"hook_mfa_verification_attempt_enabled,omitempty"`
	// HookMFAVerificationAttemptSecrets corresponds to the "hook_mfa_verification_attempt_secrets" API field.
	HookMFAVerificationAttemptSecrets Secret `json:"hook_mfa_verification_attempt_secrets,omitzero"`
	// HookMFAVerificationAttemptURI corresponds to the "hook_mfa_verification_attempt_uri" API field.
	HookMFAVerificationAttemptURI string `json:"hook_mfa_verification_attempt_uri,omitempty"`
	// HookPasswordVerificationAttemptEnabled corresponds to the "hook_password_verification_attempt_enabled" API field.
	HookPasswordVerificationAttemptEnabled bool `json:"hook_password_verification_attempt_enabled,omitempty"`
	// HookPasswordVerificationAttemptSecrets corresponds to the "hook_password_verification_attempt_secrets" API field.
	HookPasswordVerificationAttemptSecrets Secret `json:"hook_password_verification_attempt_secrets,omitzero"`
	// HookPasswordVerificationAttemptURI corresponds to the "hook_password_verification_attempt_uri" API field.
	HookPasswordVerificationAttemptURI string `json:"hook_password_verification_attempt_uri,omitempty"`
	// HookSendEmailEnabled corresponds to the "hook_send_email_enabled" API field.
	HookSendEmailEnabled bool `json:"hook_send_email_enabled,omitempty"`
	// HookSendEmailSecrets corresponds to the "hook_send_email_secrets" API field.
	HookSendEmailSecrets Secret `json:"hook_send_email_secrets,omitzero"`
	// HookSendEmailURI corresponds to the "hook_send_email_uri" API field.
	HookSendEmailURI string `json:"hook_send_email_uri,omitempty"`
	// HookSendSMSEnabled corresponds to the "hook_send_sms_enabled" API field.
	HookSendSMSEnabled bool `json:"hook_send_sms_enabled,omitempty"`
	// HookSendSMSSecrets corresponds to the "hook_send_sms_secrets" API field.
	HookSendSMSSecrets Secret `json:"hook_send_sms_secrets,omitzero"`
	// HookSendSMSURI corresponds to the "hook_send_sms_uri" API field.
	HookSendSMSURI string `json:"hook_send_sms_uri,omitempty"`
	// JWTExp corresponds to the "jwt_exp" API field.
	JWTExp int64 `json:"jwt_exp,omitempty"`
	// MailerAllowUnverifiedEmailSignIns corresponds to the "mailer_allow_unverified_email_sign_ins" API field.
	MailerAllowUnverifiedEmailSignIns bool `json:"mailer_allow_unverified_email_sign_ins,omitempty"`
	// MailerAutoconfirm corresponds to the "mailer_autoconfirm" API field.
	MailerAutoconfirm bool `json:"mailer_autoconfirm,omitempty"`
	// MailerNotificationsEmailChangedEnabled corresponds to the "mailer_notifications_email_changed_enabled" API field.
	MailerNotificationsEmailChangedEnabled bool `json:"mailer_notifications_email_changed_enabled,omitempty"`
	// MailerNotificationsIdentityLinkedEnabled corresponds to the "mailer_notifications_identity_linked_enabled" API field.
	MailerNotificationsIdentityLinkedEnabled bool `json:"mailer_notifications_identity_linked_enabled,omitempty"`
	// MailerNotificationsIdentityUnlinkedEnabled corresponds to the "mailer_notifications_identity_unlinked_enabled" API field.
	MailerNotificationsIdentityUnlinkedEnabled bool `json:"mailer_notifications_identity_unlinked_enabled,omitempty"`
	// MailerNotificationsMFAFactorEnrolledEnabled corresponds to the "mailer_notifications_mfa_factor_enrolled_enabled" API field.
	MailerNotificationsMFAFactorEnrolledEnabled bool `json:"mailer_notifications_mfa_factor_enrolled_enabled,omitempty"`
	// MailerNotificationsMFAFactorUnenrolledEnabled corresponds to the "mailer_notifications_mfa_factor_unenrolled_enabled" API field.
	MailerNotificationsMFAFactorUnenrolledEnabled bool `json:"mailer_notifications_mfa_factor_unenrolled_enabled,omitempty"`
	// MailerNotificationsPasswordChangedEnabled corresponds to the "mailer_notifications_password_changed_enabled" API field.
	MailerNotificationsPasswordChangedEnabled bool `json:"mailer_notifications_password_changed_enabled,omitempty"`
	// MailerNotificationsPhoneChangedEnabled corresponds to the "mailer_notifications_phone_changed_enabled" API field.
	MailerNotificationsPhoneChangedEnabled bool `json:"mailer_notifications_phone_changed_enabled,omitempty"`
	// MailerOTPExp corresponds to the "mailer_otp_exp" API field.
	MailerOTPExp int64 `json:"mailer_otp_exp"`
	// MailerOTPLength corresponds to the "mailer_otp_length" API field.
	MailerOTPLength int64 `json:"mailer_otp_length,omitempty"`
	// MailerSecureEmailChangeEnabled corresponds to the "mailer_secure_email_change_enabled" API field.
	MailerSecureEmailChangeEnabled bool `json:"mailer_secure_email_change_enabled,omitempty"`
	// MailerSubjectsConfirmation corresponds to the "mailer_subjects_confirmation" API field.
	MailerSubjectsConfirmation string `json:"mailer_subjects_confirmation,omitempty"`
	// MailerSubjectsEmailChange corresponds to the "mailer_subjects_email_change" API field.
	MailerSubjectsEmailChange string `json:"mailer_subjects_email_change,omitempty"`
	// MailerSubjectsEmailChangedNotification corresponds to the "mailer_subjects_email_changed_notification" API field.
	MailerSubjectsEmailChangedNotification string `json:"mailer_subjects_email_changed_notification,omitempty"`
	// MailerSubjectsIdentityLinkedNotification corresponds to the "mailer_subjects_identity_linked_notification" API field.
	MailerSubjectsIdentityLinkedNotification string `json:"mailer_subjects_identity_linked_notification,omitempty"`
	// MailerSubjectsIdentityUnlinkedNotification corresponds to the "mailer_subjects_identity_unlinked_notification" API field.
	MailerSubjectsIdentityUnlinkedNotification string `json:"mailer_subjects_identity_unlinked_notification,omitempty"`
	// MailerSubjectsInvite corresponds to the "mailer_subjects_invite" API field.
	MailerSubjectsInvite string `json:"mailer_subjects_invite,omitempty"`
	// MailerSubjectsMagicLink corresponds to the "mailer_subjects_magic_link" API field.
	MailerSubjectsMagicLink string `json:"mailer_subjects_magic_link,omitempty"`
	// MailerSubjectsMFAFactorEnrolledNotification corresponds to the "mailer_subjects_mfa_factor_enrolled_notification" API field.
	MailerSubjectsMFAFactorEnrolledNotification string `json:"mailer_subjects_mfa_factor_enrolled_notification,omitempty"`
	// MailerSubjectsMFAFactorUnenrolledNotification corresponds to the "mailer_subjects_mfa_factor_unenrolled_notification" API field.
	MailerSubjectsMFAFactorUnenrolledNotification string `json:"mailer_subjects_mfa_factor_unenrolled_notification,omitempty"`
	// MailerSubjectsPasswordChangedNotification corresponds to the "mailer_subjects_password_changed_notification" API field.
	MailerSubjectsPasswordChangedNotification string `json:"mailer_subjects_password_changed_notification,omitempty"`
	// MailerSubjectsPhoneChangedNotification corresponds to the "mailer_subjects_phone_changed_notification" API field.
	MailerSubjectsPhoneChangedNotification string `json:"mailer_subjects_phone_changed_notification,omitempty"`
	// MailerSubjectsReauthentication corresponds to the "mailer_subjects_reauthentication" API field.
	MailerSubjectsReauthentication string `json:"mailer_subjects_reauthentication,omitempty"`
	// MailerSubjectsRecovery corresponds to the "mailer_subjects_recovery" API field.
	MailerSubjectsRecovery string `json:"mailer_subjects_recovery,omitempty"`
	// MailerTemplatesConfirmationContent corresponds to the "mailer_templates_confirmation_content" API field.
	MailerTemplatesConfirmationContent string `json:"mailer_templates_confirmation_content,omitempty"`
	// MailerTemplatesEmailChangeContent corresponds to the "mailer_templates_email_change_content" API field.
	MailerTemplatesEmailChangeContent string `json:"mailer_templates_email_change_content,omitempty"`
	// MailerTemplatesEmailChangedNotificationContent corresponds to the "mailer_templates_email_changed_notification_content" API field.
	MailerTemplatesEmailChangedNotificationContent string `json:"mailer_templates_email_changed_notification_content,omitempty"`
	// MailerTemplatesIdentityLinkedNotificationContent corresponds to the "mailer_templates_identity_linked_notification_content" API field.
	MailerTemplatesIdentityLinkedNotificationContent string `json:"mailer_templates_identity_linked_notification_content,omitempty"`
	// MailerTemplatesIdentityUnlinkedNotificationContent corresponds to the "mailer_templates_identity_unlinked_notification_content" API field.
	MailerTemplatesIdentityUnlinkedNotificationContent string `json:"mailer_templates_identity_unlinked_notification_content,omitempty"`
	// MailerTemplatesInviteContent corresponds to the "mailer_templates_invite_content" API field.
	MailerTemplatesInviteContent string `json:"mailer_templates_invite_content,omitempty"`
	// MailerTemplatesMagicLinkContent corresponds to the "mailer_templates_magic_link_content" API field.
	MailerTemplatesMagicLinkContent string `json:"mailer_templates_magic_link_content,omitempty"`
	// MailerTemplatesMFAFactorEnrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_enrolled_notification_content" API field.
	MailerTemplatesMFAFactorEnrolledNotificationContent string `json:"mailer_templates_mfa_factor_enrolled_notification_content,omitempty"`
	// MailerTemplatesMFAFactorUnenrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_unenrolled_notification_content" API field.
	MailerTemplatesMFAFactorUnenrolledNotificationContent string `json:"mailer_templates_mfa_factor_unenrolled_notification_content,omitempty"`
	// MailerTemplatesPasswordChangedNotificationContent corresponds to the "mailer_templates_password_changed_notification_content" API field.
	MailerTemplatesPasswordChangedNotificationContent string `json:"mailer_templates_password_changed_notification_content,omitempty"`
	// MailerTemplatesPhoneChangedNotificationContent corresponds to the "mailer_templates_phone_changed_notification_content" API field.
	MailerTemplatesPhoneChangedNotificationContent string `json:"mailer_templates_phone_changed_notification_content,omitempty"`
	// MailerTemplatesReauthenticationContent corresponds to the "mailer_templates_reauthentication_content" API field.
	MailerTemplatesReauthenticationContent string `json:"mailer_templates_reauthentication_content,omitempty"`
	// MailerTemplatesRecoveryContent corresponds to the "mailer_templates_recovery_content" API field.
	MailerTemplatesRecoveryContent string `json:"mailer_templates_recovery_content,omitempty"`
	// MFAMaxEnrolledFactors corresponds to the "mfa_max_enrolled_factors" API field.
	MFAMaxEnrolledFactors int64 `json:"mfa_max_enrolled_factors,omitempty"`
	// MFAPhoneEnrollEnabled corresponds to the "mfa_phone_enroll_enabled" API field.
	MFAPhoneEnrollEnabled bool `json:"mfa_phone_enroll_enabled,omitempty"`
	// MFAPhoneMaxFrequency corresponds to the "mfa_phone_max_frequency" API field.
	MFAPhoneMaxFrequency int64 `json:"mfa_phone_max_frequency,omitempty"`
	// MFAPhoneOTPLength corresponds to the "mfa_phone_otp_length" API field.
	MFAPhoneOTPLength int64 `json:"mfa_phone_otp_length"`
	// MFAPhoneTemplate corresponds to the "mfa_phone_template" API field.
	MFAPhoneTemplate string `json:"mfa_phone_template,omitempty"`
	// MFAPhoneVerifyEnabled corresponds to the "mfa_phone_verify_enabled" API field.
	MFAPhoneVerifyEnabled bool `json:"mfa_phone_verify_enabled,omitempty"`
	// MFATOTPEnrollEnabled corresponds to the "mfa_totp_enroll_enabled" API field.
	MFATOTPEnrollEnabled bool `json:"mfa_totp_enroll_enabled,omitempty"`
	// MFATOTPVerifyEnabled corresponds to the "mfa_totp_verify_enabled" API field.
	MFATOTPVerifyEnabled bool `json:"mfa_totp_verify_enabled,omitempty"`
	// MFAWebAuthnEnrollEnabled corresponds to the "mfa_web_authn_enroll_enabled" API field.
	MFAWebAuthnEnrollEnabled bool `json:"mfa_web_authn_enroll_enabled,omitempty"`
	// MFAWebAuthnVerifyEnabled corresponds to the "mfa_web_authn_verify_enabled" API field.
	MFAWebAuthnVerifyEnabled bool `json:"mfa_web_authn_verify_enabled,omitempty"`
	// NimbusOAUTHClientID corresponds to the "nimbus_oauth_client_id" API field.
	NimbusOAUTHClientID string `json:"nimbus_oauth_client_id,omitempty"`
	// NimbusOAUTHClientSecret corresponds to the "nimbus_oauth_client_secret" API field.
	NimbusOAUTHClientSecret Secret `json:"nimbus_oauth_client_secret,omitzero"`
	// NimbusOAUTHEmailOptional corresponds to the "nimbus_oauth_email_optional" API field.
	NimbusOAUTHEmailOptional bool `json:"nimbus_oauth_email_optional,omitempty"`
	// OAUTHServerAllowDynamicRegistration corresponds to the "oauth_server_allow_dynamic_registration" API field.
	OAUTHServerAllowDynamicRegistration bool `json:"oauth_server_allow_dynamic_registration"`
	// OAUTHServerAuthorizationPath corresponds to the "oauth_server_authorization_path" API field.
	OAUTHServerAuthorizationPath string `json:"oauth_server_authorization_path,omitempty"`
	// OAUTHServerEnabled corresponds to the "oauth_server_enabled" API field.
	OAUTHServerEnabled bool `json:"oauth_server_enabled"`
	// PasskeyEnabled corresponds to the "passkey_enabled" API field.
	PasskeyEnabled bool `json:"passkey_enabled"`
	// PasswordHibpEnabled corresponds to the "password_hibp_enabled" API field.
	PasswordHibpEnabled bool `json:"password_hibp_enabled,omitempty"`
	// PasswordMinLength corresponds to the "password_min_length" API field.
	PasswordMinLength int64 `json:"password_min_length,omitempty"`
	// PasswordRequiredCharacters corresponds to the "password_required_characters" API field.
	PasswordRequiredCharacters string `json:"password_required_characters,omitempty"`
	// RateLimitAnonymousUsers corresponds to the "rate_limit_anonymous_users" API field.
	RateLimitAnonymousUsers int64 `json:"rate_limit_anonymous_users,omitempty"`
	// RateLimitEmailSent corresponds to the "rate_limit_email_sent" API field.
	RateLimitEmailSent int64 `json:"rate_limit_email_sent,omitempty"`
	// RateLimitOTP corresponds to the "rate_limit_otp" API field.
	RateLimitOTP int64 `json:"rate_limit_otp,omitempty"`
	// RateLimitSMSSent corresponds to the "rate_limit_sms_sent" API field.
	RateLimitSMSSent int64 `json:"rate_limit_sms_sent,omitempty"`
	// RateLimitTokenRefresh corresponds to the "rate_limit_token_refresh" API field.
	RateLimitTokenRefresh int64 `json:"rate_limit_token_refresh,omitempty"`
	// RateLimitVerify corresponds to the "rate_limit_verify" API field.
	RateLimitVerify int64 `json:"rate_limit_verify,omitempty"`
	// RateLimitWeb3 corresponds to the "rate_limit_web3" API field.
	RateLimitWeb3 int64 `json:"rate_limit_web3,omitempty"`
	// RefreshTokenRotationEnabled corresponds to the "refresh_token_rotation_enabled" API field.
	RefreshTokenRotationEnabled bool `json:"refresh_token_rotation_enabled,omitempty"`
	// SAMLAllowEncryptedAssertions corresponds to the "saml_allow_encrypted_assertions" API field.
	SAMLAllowEncryptedAssertions bool `json:"saml_allow_encrypted_assertions,omitempty"`
	// SAMLEnabled corresponds to the "saml_enabled" API field.
	SAMLEnabled bool `json:"saml_enabled,omitempty"`
	// SAMLExternalURL corresponds to the "saml_external_url" API field.
	SAMLExternalURL string `json:"saml_external_url,omitempty"`
	// SecurityCaptchaEnabled corresponds to the "security_captcha_enabled" API field.
	SecurityCaptchaEnabled bool `json:"security_captcha_enabled,omitempty"`
	// SecurityCaptchaProvider corresponds to the "security_captcha_provider" API field.
	SecurityCaptchaProvider string `json:"security_captcha_provider,omitempty"`
	// SecurityCaptchaSecret corresponds to the "security_captcha_secret" API field.
	SecurityCaptchaSecret Secret `json:"security_captcha_secret,omitzero"`
	// SecurityManualLinkingEnabled corresponds to the "security_manual_linking_enabled" API field.
	SecurityManualLinkingEnabled bool `json:"security_manual_linking_enabled,omitempty"`
	// SecurityRefreshTokenReuseInterval corresponds to the "security_refresh_token_reuse_interval" API field.
	SecurityRefreshTokenReuseInterval int64 `json:"security_refresh_token_reuse_interval,omitempty"`
	// SecuritySbForwardedForEnabled corresponds to the "security_sb_forwarded_for_enabled" API field.
	SecuritySbForwardedForEnabled bool `json:"security_sb_forwarded_for_enabled,omitempty"`
	// SecurityUpdatePasswordRequireCurrentPassword corresponds to the "security_update_password_require_current_password" API field.
	SecurityUpdatePasswordRequireCurrentPassword bool `json:"security_update_password_require_current_password,omitempty"`
	// SecurityUpdatePasswordRequireReauthentication corresponds to the "security_update_password_require_reauthentication" API field.
	SecurityUpdatePasswordRequireReauthentication bool `json:"security_update_password_require_reauthentication,omitempty"`
	// SessionsInactivityTimeout corresponds to the "sessions_inactivity_timeout" API field.
	SessionsInactivityTimeout float64 `json:"sessions_inactivity_timeout,omitempty"`
	// SessionsSinglePerUser corresponds to the "sessions_single_per_user" API field.
	SessionsSinglePerUser bool `json:"sessions_single_per_user,omitempty"`
	// SessionsTags corresponds to the "sessions_tags" API field.
	SessionsTags string `json:"sessions_tags,omitempty"`
	// SessionsTimebox corresponds to the "sessions_timebox" API field.
	SessionsTimebox float64 `json:"sessions_timebox,omitempty"`
	// SiteURL corresponds to the "site_url" API field.
	SiteURL string `json:"site_url,omitempty"`
	// SMSAutoconfirm corresponds to the "sms_autoconfirm" API field.
	SMSAutoconfirm bool `json:"sms_autoconfirm,omitempty"`
	// SMSMaxFrequency corresponds to the "sms_max_frequency" API field.
	SMSMaxFrequency int64 `json:"sms_max_frequency,omitempty"`
	// SMSMessagebirdAccessKey corresponds to the "sms_messagebird_access_key" API field.
	SMSMessagebirdAccessKey Secret `json:"sms_messagebird_access_key,omitzero"`
	// SMSMessagebirdOriginator corresponds to the "sms_messagebird_originator" API field.
	SMSMessagebirdOriginator string `json:"sms_messagebird_originator,omitempty"`
	// SMSOTPExp corresponds to the "sms_otp_exp" API field.
	SMSOTPExp int64 `json:"sms_otp_exp,omitempty"`
	// SMSOTPLength corresponds to the "sms_otp_length" API field.
	SMSOTPLength int64 `json:"sms_otp_length"`
	// SMSProvider corresponds to the "sms_provider" API field.
	SMSProvider string `json:"sms_provider,omitempty"`
	// SMSTemplate corresponds to the "sms_template" API field.
	SMSTemplate string `json:"sms_template,omitempty"`
	// SMSTestOTP corresponds to the "sms_test_otp" API field.
	SMSTestOTP string `json:"sms_test_otp,omitempty"`
	// SMSTestOTPValidUntil corresponds to the "sms_test_otp_valid_until" API field.
	SMSTestOTPValidUntil string `json:"sms_test_otp_valid_until,omitempty"`
	// SMSTextlocalAPIKey corresponds to the "sms_textlocal_api_key" API field.
	SMSTextlocalAPIKey Secret `json:"sms_textlocal_api_key,omitzero"`
	// SMSTextlocalSender corresponds to the "sms_textlocal_sender" API field.
	SMSTextlocalSender string `json:"sms_textlocal_sender,omitempty"`
	// SMSTwilioAccountSid corresponds to the "sms_twilio_account_sid" API field.
	SMSTwilioAccountSid string `json:"sms_twilio_account_sid,omitempty"`
	// SMSTwilioAuthToken corresponds to the "sms_twilio_auth_token" API field.
	SMSTwilioAuthToken Secret `json:"sms_twilio_auth_token,omitzero"`
	// SMSTwilioContentSid corresponds to the "sms_twilio_content_sid" API field.
	SMSTwilioContentSid string `json:"sms_twilio_content_sid,omitempty"`
	// SMSTwilioMessageServiceSid corresponds to the "sms_twilio_message_service_sid" API field.
	SMSTwilioMessageServiceSid string `json:"sms_twilio_message_service_sid,omitempty"`
	// SMSTwilioVerifyAccountSid corresponds to the "sms_twilio_verify_account_sid" API field.
	SMSTwilioVerifyAccountSid string `json:"sms_twilio_verify_account_sid,omitempty"`
	// SMSTwilioVerifyAuthToken corresponds to the "sms_twilio_verify_auth_token" API field.
	SMSTwilioVerifyAuthToken Secret `json:"sms_twilio_verify_auth_token,omitzero"`
	// SMSTwilioVerifyMessageServiceSid corresponds to the "sms_twilio_verify_message_service_sid" API field.
	SMSTwilioVerifyMessageServiceSid string `json:"sms_twilio_verify_message_service_sid,omitempty"`
	// SMSVonageAPIKey corresponds to the "sms_vonage_api_key" API field.
	SMSVonageAPIKey Secret `json:"sms_vonage_api_key,omitzero"`
	// SMSVonageAPISecret corresponds to the "sms_vonage_api_secret" API field.
	SMSVonageAPISecret Secret `json:"sms_vonage_api_secret,omitzero"`
	// SMSVonageFrom corresponds to the "sms_vonage_from" API field.
	SMSVonageFrom string `json:"sms_vonage_from,omitempty"`
	// SMTPAdminEmail corresponds to the "smtp_admin_email" API field.
	SMTPAdminEmail string `json:"smtp_admin_email,omitempty"`
	// SMTPHost corresponds to the "smtp_host" API field.
	SMTPHost string `json:"smtp_host,omitempty"`
	// SMTPMaxFrequency corresponds to the "smtp_max_frequency" API field.
	SMTPMaxFrequency int64 `json:"smtp_max_frequency,omitempty"`
	// SMTPPass corresponds to the "smtp_pass" API field.
	SMTPPass Secret `json:"smtp_pass,omitzero"`
	// SMTPPort corresponds to the "smtp_port" API field.
	SMTPPort string `json:"smtp_port,omitempty"`
	// SMTPSenderName corresponds to the "smtp_sender_name" API field.
	SMTPSenderName string `json:"smtp_sender_name,omitempty"`
	// SMTPUser corresponds to the "smtp_user" API field.
	SMTPUser string `json:"smtp_user,omitempty"`
	// URIAllowList corresponds to the "uri_allow_list" API field.
	URIAllowList string `json:"uri_allow_list,omitempty"`
	// WebauthnRpDisplayName corresponds to the "webauthn_rp_display_name" API field.
	WebauthnRpDisplayName string `json:"webauthn_rp_display_name,omitempty"`
	// WebauthnRpID corresponds to the "webauthn_rp_id" API field.
	WebauthnRpID string `json:"webauthn_rp_id,omitempty"`
	// WebauthnRpOrigins corresponds to the "webauthn_rp_origins" API field.
	WebauthnRpOrigins string `json:"webauthn_rp_origins,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

AuthConfigResponse represents the AuthConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `APIMaxRequestDuration` (`int64`) — tag ``json:"api_max_request_duration,omitempty"``: APIMaxRequestDuration corresponds to the "api_max_request_duration" API field.
- `CustomOAUTHEnabled` (`bool`) — tag ``json:"custom_oauth_enabled"``: CustomOAUTHEnabled corresponds to the "custom_oauth_enabled" API field.
- `CustomOAUTHMaxProviders` (`int64`) — tag ``json:"custom_oauth_max_providers"``: CustomOAUTHMaxProviders corresponds to the "custom_oauth_max_providers" API field.
- `DBMaxPoolSize` (`int64`) — tag ``json:"db_max_pool_size,omitempty"``: DBMaxPoolSize corresponds to the "db_max_pool_size" API field.
- `DBMaxPoolSizeUnit` (`string`) — tag ``json:"db_max_pool_size_unit,omitempty"``: DBMaxPoolSizeUnit corresponds to the "db_max_pool_size_unit" API field.
- `DisableSignup` (`bool`) — tag ``json:"disable_signup,omitempty"``: DisableSignup corresponds to the "disable_signup" API field.
- `ExternalAnonymousUsersEnabled` (`bool`) — tag ``json:"external_anonymous_users_enabled,omitempty"``: ExternalAnonymousUsersEnabled corresponds to the "external_anonymous_users_enabled" API field.
- `ExternalAppleAdditionalClientIDS` (`string`) — tag ``json:"external_apple_additional_client_ids,omitempty"``: ExternalAppleAdditionalClientIDS corresponds to the "external_apple_additional_client_ids" API field.
- `ExternalAppleClientID` (`string`) — tag ``json:"external_apple_client_id,omitempty"``: ExternalAppleClientID corresponds to the "external_apple_client_id" API field.
- `ExternalAppleEmailOptional` (`bool`) — tag ``json:"external_apple_email_optional,omitempty"``: ExternalAppleEmailOptional corresponds to the "external_apple_email_optional" API field.
- `ExternalAppleEnabled` (`bool`) — tag ``json:"external_apple_enabled,omitempty"``: ExternalAppleEnabled corresponds to the "external_apple_enabled" API field.
- `ExternalAppleSecret` (`Secret`) — tag ``json:"external_apple_secret,omitzero"``: ExternalAppleSecret corresponds to the "external_apple_secret" API field.
- `ExternalAzureClientID` (`string`) — tag ``json:"external_azure_client_id,omitempty"``: ExternalAzureClientID corresponds to the "external_azure_client_id" API field.
- `ExternalAzureEmailOptional` (`bool`) — tag ``json:"external_azure_email_optional,omitempty"``: ExternalAzureEmailOptional corresponds to the "external_azure_email_optional" API field.
- `ExternalAzureEnabled` (`bool`) — tag ``json:"external_azure_enabled,omitempty"``: ExternalAzureEnabled corresponds to the "external_azure_enabled" API field.
- `ExternalAzureSecret` (`Secret`) — tag ``json:"external_azure_secret,omitzero"``: ExternalAzureSecret corresponds to the "external_azure_secret" API field.
- `ExternalAzureURL` (`string`) — tag ``json:"external_azure_url,omitempty"``: ExternalAzureURL corresponds to the "external_azure_url" API field.
- `ExternalBitbucketClientID` (`string`) — tag ``json:"external_bitbucket_client_id,omitempty"``: ExternalBitbucketClientID corresponds to the "external_bitbucket_client_id" API field.
- `ExternalBitbucketEmailOptional` (`bool`) — tag ``json:"external_bitbucket_email_optional,omitempty"``: ExternalBitbucketEmailOptional corresponds to the "external_bitbucket_email_optional" API field.
- `ExternalBitbucketEnabled` (`bool`) — tag ``json:"external_bitbucket_enabled,omitempty"``: ExternalBitbucketEnabled corresponds to the "external_bitbucket_enabled" API field.
- `ExternalBitbucketSecret` (`Secret`) — tag ``json:"external_bitbucket_secret,omitzero"``: ExternalBitbucketSecret corresponds to the "external_bitbucket_secret" API field.
- `ExternalDiscordClientID` (`string`) — tag ``json:"external_discord_client_id,omitempty"``: ExternalDiscordClientID corresponds to the "external_discord_client_id" API field.
- `ExternalDiscordEmailOptional` (`bool`) — tag ``json:"external_discord_email_optional,omitempty"``: ExternalDiscordEmailOptional corresponds to the "external_discord_email_optional" API field.
- `ExternalDiscordEnabled` (`bool`) — tag ``json:"external_discord_enabled,omitempty"``: ExternalDiscordEnabled corresponds to the "external_discord_enabled" API field.
- `ExternalDiscordSecret` (`Secret`) — tag ``json:"external_discord_secret,omitzero"``: ExternalDiscordSecret corresponds to the "external_discord_secret" API field.
- `ExternalEmailEnabled` (`bool`) — tag ``json:"external_email_enabled,omitempty"``: ExternalEmailEnabled corresponds to the "external_email_enabled" API field.
- `ExternalEmailMagicLinkDisabled` (`bool`) — tag ``json:"external_email_magic_link_disabled,omitempty"``: ExternalEmailMagicLinkDisabled corresponds to the "external_email_magic_link_disabled" API field.
- `ExternalFacebookClientID` (`string`) — tag ``json:"external_facebook_client_id,omitempty"``: ExternalFacebookClientID corresponds to the "external_facebook_client_id" API field.
- `ExternalFacebookEmailOptional` (`bool`) — tag ``json:"external_facebook_email_optional,omitempty"``: ExternalFacebookEmailOptional corresponds to the "external_facebook_email_optional" API field.
- `ExternalFacebookEnabled` (`bool`) — tag ``json:"external_facebook_enabled,omitempty"``: ExternalFacebookEnabled corresponds to the "external_facebook_enabled" API field.
- `ExternalFacebookSecret` (`Secret`) — tag ``json:"external_facebook_secret,omitzero"``: ExternalFacebookSecret corresponds to the "external_facebook_secret" API field.
- `ExternalFigmaClientID` (`string`) — tag ``json:"external_figma_client_id,omitempty"``: ExternalFigmaClientID corresponds to the "external_figma_client_id" API field.
- `ExternalFigmaEmailOptional` (`bool`) — tag ``json:"external_figma_email_optional,omitempty"``: ExternalFigmaEmailOptional corresponds to the "external_figma_email_optional" API field.
- `ExternalFigmaEnabled` (`bool`) — tag ``json:"external_figma_enabled,omitempty"``: ExternalFigmaEnabled corresponds to the "external_figma_enabled" API field.
- `ExternalFigmaSecret` (`Secret`) — tag ``json:"external_figma_secret,omitzero"``: ExternalFigmaSecret corresponds to the "external_figma_secret" API field.
- `ExternalGithubClientID` (`string`) — tag ``json:"external_github_client_id,omitempty"``: ExternalGithubClientID corresponds to the "external_github_client_id" API field.
- `ExternalGithubEmailOptional` (`bool`) — tag ``json:"external_github_email_optional,omitempty"``: ExternalGithubEmailOptional corresponds to the "external_github_email_optional" API field.
- `ExternalGithubEnabled` (`bool`) — tag ``json:"external_github_enabled,omitempty"``: ExternalGithubEnabled corresponds to the "external_github_enabled" API field.
- `ExternalGithubSecret` (`Secret`) — tag ``json:"external_github_secret,omitzero"``: ExternalGithubSecret corresponds to the "external_github_secret" API field.
- `ExternalGitlabClientID` (`string`) — tag ``json:"external_gitlab_client_id,omitempty"``: ExternalGitlabClientID corresponds to the "external_gitlab_client_id" API field.
- `ExternalGitlabEmailOptional` (`bool`) — tag ``json:"external_gitlab_email_optional,omitempty"``: ExternalGitlabEmailOptional corresponds to the "external_gitlab_email_optional" API field.
- `ExternalGitlabEnabled` (`bool`) — tag ``json:"external_gitlab_enabled,omitempty"``: ExternalGitlabEnabled corresponds to the "external_gitlab_enabled" API field.
- `ExternalGitlabSecret` (`Secret`) — tag ``json:"external_gitlab_secret,omitzero"``: ExternalGitlabSecret corresponds to the "external_gitlab_secret" API field.
- `ExternalGitlabURL` (`string`) — tag ``json:"external_gitlab_url,omitempty"``: ExternalGitlabURL corresponds to the "external_gitlab_url" API field.
- `ExternalGoogleAdditionalClientIDS` (`string`) — tag ``json:"external_google_additional_client_ids,omitempty"``: ExternalGoogleAdditionalClientIDS corresponds to the "external_google_additional_client_ids" API field.
- `ExternalGoogleClientID` (`string`) — tag ``json:"external_google_client_id,omitempty"``: ExternalGoogleClientID corresponds to the "external_google_client_id" API field.
- `ExternalGoogleEmailOptional` (`bool`) — tag ``json:"external_google_email_optional,omitempty"``: ExternalGoogleEmailOptional corresponds to the "external_google_email_optional" API field.
- `ExternalGoogleEnabled` (`bool`) — tag ``json:"external_google_enabled,omitempty"``: ExternalGoogleEnabled corresponds to the "external_google_enabled" API field.
- `ExternalGoogleSecret` (`Secret`) — tag ``json:"external_google_secret,omitzero"``: ExternalGoogleSecret corresponds to the "external_google_secret" API field.
- `ExternalGoogleSkipNonceCheck` (`bool`) — tag ``json:"external_google_skip_nonce_check,omitempty"``: ExternalGoogleSkipNonceCheck corresponds to the "external_google_skip_nonce_check" API field.
- `ExternalKakaoClientID` (`string`) — tag ``json:"external_kakao_client_id,omitempty"``: ExternalKakaoClientID corresponds to the "external_kakao_client_id" API field.
- `ExternalKakaoEmailOptional` (`bool`) — tag ``json:"external_kakao_email_optional,omitempty"``: ExternalKakaoEmailOptional corresponds to the "external_kakao_email_optional" API field.
- `ExternalKakaoEnabled` (`bool`) — tag ``json:"external_kakao_enabled,omitempty"``: ExternalKakaoEnabled corresponds to the "external_kakao_enabled" API field.
- `ExternalKakaoSecret` (`Secret`) — tag ``json:"external_kakao_secret,omitzero"``: ExternalKakaoSecret corresponds to the "external_kakao_secret" API field.
- `ExternalKeycloakClientID` (`string`) — tag ``json:"external_keycloak_client_id,omitempty"``: ExternalKeycloakClientID corresponds to the "external_keycloak_client_id" API field.
- `ExternalKeycloakEmailOptional` (`bool`) — tag ``json:"external_keycloak_email_optional,omitempty"``: ExternalKeycloakEmailOptional corresponds to the "external_keycloak_email_optional" API field.
- `ExternalKeycloakEnabled` (`bool`) — tag ``json:"external_keycloak_enabled,omitempty"``: ExternalKeycloakEnabled corresponds to the "external_keycloak_enabled" API field.
- `ExternalKeycloakSecret` (`Secret`) — tag ``json:"external_keycloak_secret,omitzero"``: ExternalKeycloakSecret corresponds to the "external_keycloak_secret" API field.
- `ExternalKeycloakURL` (`string`) — tag ``json:"external_keycloak_url,omitempty"``: ExternalKeycloakURL corresponds to the "external_keycloak_url" API field.
- `ExternalLinkedinOIDCClientID` (`string`) — tag ``json:"external_linkedin_oidc_client_id,omitempty"``: ExternalLinkedinOIDCClientID corresponds to the "external_linkedin_oidc_client_id" API field.
- `ExternalLinkedinOIDCEmailOptional` (`bool`) — tag ``json:"external_linkedin_oidc_email_optional,omitempty"``: ExternalLinkedinOIDCEmailOptional corresponds to the "external_linkedin_oidc_email_optional" API field.
- `ExternalLinkedinOIDCEnabled` (`bool`) — tag ``json:"external_linkedin_oidc_enabled,omitempty"``: ExternalLinkedinOIDCEnabled corresponds to the "external_linkedin_oidc_enabled" API field.
- `ExternalLinkedinOIDCSecret` (`Secret`) — tag ``json:"external_linkedin_oidc_secret,omitzero"``: ExternalLinkedinOIDCSecret corresponds to the "external_linkedin_oidc_secret" API field.
- `ExternalNotionClientID` (`string`) — tag ``json:"external_notion_client_id,omitempty"``: ExternalNotionClientID corresponds to the "external_notion_client_id" API field.
- `ExternalNotionEmailOptional` (`bool`) — tag ``json:"external_notion_email_optional,omitempty"``: ExternalNotionEmailOptional corresponds to the "external_notion_email_optional" API field.
- `ExternalNotionEnabled` (`bool`) — tag ``json:"external_notion_enabled,omitempty"``: ExternalNotionEnabled corresponds to the "external_notion_enabled" API field.
- `ExternalNotionSecret` (`Secret`) — tag ``json:"external_notion_secret,omitzero"``: ExternalNotionSecret corresponds to the "external_notion_secret" API field.
- `ExternalPhoneEnabled` (`bool`) — tag ``json:"external_phone_enabled,omitempty"``: ExternalPhoneEnabled corresponds to the "external_phone_enabled" API field.
- `ExternalSlackClientID` (`string`) — tag ``json:"external_slack_client_id,omitempty"``: ExternalSlackClientID corresponds to the "external_slack_client_id" API field.
- `ExternalSlackEmailOptional` (`bool`) — tag ``json:"external_slack_email_optional,omitempty"``: ExternalSlackEmailOptional corresponds to the "external_slack_email_optional" API field.
- `ExternalSlackEnabled` (`bool`) — tag ``json:"external_slack_enabled,omitempty"``: ExternalSlackEnabled corresponds to the "external_slack_enabled" API field.
- `ExternalSlackOIDCClientID` (`string`) — tag ``json:"external_slack_oidc_client_id,omitempty"``: ExternalSlackOIDCClientID corresponds to the "external_slack_oidc_client_id" API field.
- `ExternalSlackOIDCEmailOptional` (`bool`) — tag ``json:"external_slack_oidc_email_optional,omitempty"``: ExternalSlackOIDCEmailOptional corresponds to the "external_slack_oidc_email_optional" API field.
- `ExternalSlackOIDCEnabled` (`bool`) — tag ``json:"external_slack_oidc_enabled,omitempty"``: ExternalSlackOIDCEnabled corresponds to the "external_slack_oidc_enabled" API field.
- `ExternalSlackOIDCSecret` (`Secret`) — tag ``json:"external_slack_oidc_secret,omitzero"``: ExternalSlackOIDCSecret corresponds to the "external_slack_oidc_secret" API field.
- `ExternalSlackSecret` (`Secret`) — tag ``json:"external_slack_secret,omitzero"``: ExternalSlackSecret corresponds to the "external_slack_secret" API field.
- `ExternalSpotifyClientID` (`string`) — tag ``json:"external_spotify_client_id,omitempty"``: ExternalSpotifyClientID corresponds to the "external_spotify_client_id" API field.
- `ExternalSpotifyEmailOptional` (`bool`) — tag ``json:"external_spotify_email_optional,omitempty"``: ExternalSpotifyEmailOptional corresponds to the "external_spotify_email_optional" API field.
- `ExternalSpotifyEnabled` (`bool`) — tag ``json:"external_spotify_enabled,omitempty"``: ExternalSpotifyEnabled corresponds to the "external_spotify_enabled" API field.
- `ExternalSpotifySecret` (`Secret`) — tag ``json:"external_spotify_secret,omitzero"``: ExternalSpotifySecret corresponds to the "external_spotify_secret" API field.
- `ExternalTwitchClientID` (`string`) — tag ``json:"external_twitch_client_id,omitempty"``: ExternalTwitchClientID corresponds to the "external_twitch_client_id" API field.
- `ExternalTwitchEmailOptional` (`bool`) — tag ``json:"external_twitch_email_optional,omitempty"``: ExternalTwitchEmailOptional corresponds to the "external_twitch_email_optional" API field.
- `ExternalTwitchEnabled` (`bool`) — tag ``json:"external_twitch_enabled,omitempty"``: ExternalTwitchEnabled corresponds to the "external_twitch_enabled" API field.
- `ExternalTwitchSecret` (`Secret`) — tag ``json:"external_twitch_secret,omitzero"``: ExternalTwitchSecret corresponds to the "external_twitch_secret" API field.
- `ExternalTwitterClientID` (`string`) — tag ``json:"external_twitter_client_id,omitempty"``: ExternalTwitterClientID corresponds to the "external_twitter_client_id" API field.
- `ExternalTwitterEmailOptional` (`bool`) — tag ``json:"external_twitter_email_optional,omitempty"``: ExternalTwitterEmailOptional corresponds to the "external_twitter_email_optional" API field.
- `ExternalTwitterEnabled` (`bool`) — tag ``json:"external_twitter_enabled,omitempty"``: ExternalTwitterEnabled corresponds to the "external_twitter_enabled" API field.
- `ExternalTwitterSecret` (`Secret`) — tag ``json:"external_twitter_secret,omitzero"``: ExternalTwitterSecret corresponds to the "external_twitter_secret" API field.
- `ExternalWeb3EthereumEnabled` (`bool`) — tag ``json:"external_web3_ethereum_enabled,omitempty"``: ExternalWeb3EthereumEnabled corresponds to the "external_web3_ethereum_enabled" API field.
- `ExternalWeb3SolanaEnabled` (`bool`) — tag ``json:"external_web3_solana_enabled,omitempty"``: ExternalWeb3SolanaEnabled corresponds to the "external_web3_solana_enabled" API field.
- `ExternalWorkosClientID` (`string`) — tag ``json:"external_workos_client_id,omitempty"``: ExternalWorkosClientID corresponds to the "external_workos_client_id" API field.
- `ExternalWorkosEnabled` (`bool`) — tag ``json:"external_workos_enabled,omitempty"``: ExternalWorkosEnabled corresponds to the "external_workos_enabled" API field.
- `ExternalWorkosSecret` (`Secret`) — tag ``json:"external_workos_secret,omitzero"``: ExternalWorkosSecret corresponds to the "external_workos_secret" API field.
- `ExternalWorkosURL` (`string`) — tag ``json:"external_workos_url,omitempty"``: ExternalWorkosURL corresponds to the "external_workos_url" API field.
- `ExternalXClientID` (`string`) — tag ``json:"external_x_client_id,omitempty"``: ExternalXClientID corresponds to the "external_x_client_id" API field.
- `ExternalXEmailOptional` (`bool`) — tag ``json:"external_x_email_optional,omitempty"``: ExternalXEmailOptional corresponds to the "external_x_email_optional" API field.
- `ExternalXEnabled` (`bool`) — tag ``json:"external_x_enabled,omitempty"``: ExternalXEnabled corresponds to the "external_x_enabled" API field.
- `ExternalXSecret` (`Secret`) — tag ``json:"external_x_secret,omitzero"``: ExternalXSecret corresponds to the "external_x_secret" API field.
- `ExternalZoomClientID` (`string`) — tag ``json:"external_zoom_client_id,omitempty"``: ExternalZoomClientID corresponds to the "external_zoom_client_id" API field.
- `ExternalZoomEmailOptional` (`bool`) — tag ``json:"external_zoom_email_optional,omitempty"``: ExternalZoomEmailOptional corresponds to the "external_zoom_email_optional" API field.
- `ExternalZoomEnabled` (`bool`) — tag ``json:"external_zoom_enabled,omitempty"``: ExternalZoomEnabled corresponds to the "external_zoom_enabled" API field.
- `ExternalZoomSecret` (`Secret`) — tag ``json:"external_zoom_secret,omitzero"``: ExternalZoomSecret corresponds to the "external_zoom_secret" API field.
- `HookAfterUserCreatedEnabled` (`bool`) — tag ``json:"hook_after_user_created_enabled,omitempty"``: HookAfterUserCreatedEnabled corresponds to the "hook_after_user_created_enabled" API field.
- `HookAfterUserCreatedSecrets` (`Secret`) — tag ``json:"hook_after_user_created_secrets,omitzero"``: HookAfterUserCreatedSecrets corresponds to the "hook_after_user_created_secrets" API field.
- `HookAfterUserCreatedURI` (`string`) — tag ``json:"hook_after_user_created_uri,omitempty"``: HookAfterUserCreatedURI corresponds to the "hook_after_user_created_uri" API field.
- `HookBeforeUserCreatedEnabled` (`bool`) — tag ``json:"hook_before_user_created_enabled,omitempty"``: HookBeforeUserCreatedEnabled corresponds to the "hook_before_user_created_enabled" API field.
- `HookBeforeUserCreatedSecrets` (`Secret`) — tag ``json:"hook_before_user_created_secrets,omitzero"``: HookBeforeUserCreatedSecrets corresponds to the "hook_before_user_created_secrets" API field.
- `HookBeforeUserCreatedURI` (`string`) — tag ``json:"hook_before_user_created_uri,omitempty"``: HookBeforeUserCreatedURI corresponds to the "hook_before_user_created_uri" API field.
- `HookCustomAccessTokenEnabled` (`bool`) — tag ``json:"hook_custom_access_token_enabled,omitempty"``: HookCustomAccessTokenEnabled corresponds to the "hook_custom_access_token_enabled" API field.
- `HookCustomAccessTokenSecrets` (`Secret`) — tag ``json:"hook_custom_access_token_secrets,omitzero"``: HookCustomAccessTokenSecrets corresponds to the "hook_custom_access_token_secrets" API field.
- `HookCustomAccessTokenURI` (`string`) — tag ``json:"hook_custom_access_token_uri,omitempty"``: HookCustomAccessTokenURI corresponds to the "hook_custom_access_token_uri" API field.
- `HookMFAVerificationAttemptEnabled` (`bool`) — tag ``json:"hook_mfa_verification_attempt_enabled,omitempty"``: HookMFAVerificationAttemptEnabled corresponds to the "hook_mfa_verification_attempt_enabled" API field.
- `HookMFAVerificationAttemptSecrets` (`Secret`) — tag ``json:"hook_mfa_verification_attempt_secrets,omitzero"``: HookMFAVerificationAttemptSecrets corresponds to the "hook_mfa_verification_attempt_secrets" API field.
- `HookMFAVerificationAttemptURI` (`string`) — tag ``json:"hook_mfa_verification_attempt_uri,omitempty"``: HookMFAVerificationAttemptURI corresponds to the "hook_mfa_verification_attempt_uri" API field.
- `HookPasswordVerificationAttemptEnabled` (`bool`) — tag ``json:"hook_password_verification_attempt_enabled,omitempty"``: HookPasswordVerificationAttemptEnabled corresponds to the "hook_password_verification_attempt_enabled" API field.
- `HookPasswordVerificationAttemptSecrets` (`Secret`) — tag ``json:"hook_password_verification_attempt_secrets,omitzero"``: HookPasswordVerificationAttemptSecrets corresponds to the "hook_password_verification_attempt_secrets" API field.
- `HookPasswordVerificationAttemptURI` (`string`) — tag ``json:"hook_password_verification_attempt_uri,omitempty"``: HookPasswordVerificationAttemptURI corresponds to the "hook_password_verification_attempt_uri" API field.
- `HookSendEmailEnabled` (`bool`) — tag ``json:"hook_send_email_enabled,omitempty"``: HookSendEmailEnabled corresponds to the "hook_send_email_enabled" API field.
- `HookSendEmailSecrets` (`Secret`) — tag ``json:"hook_send_email_secrets,omitzero"``: HookSendEmailSecrets corresponds to the "hook_send_email_secrets" API field.
- `HookSendEmailURI` (`string`) — tag ``json:"hook_send_email_uri,omitempty"``: HookSendEmailURI corresponds to the "hook_send_email_uri" API field.
- `HookSendSMSEnabled` (`bool`) — tag ``json:"hook_send_sms_enabled,omitempty"``: HookSendSMSEnabled corresponds to the "hook_send_sms_enabled" API field.
- `HookSendSMSSecrets` (`Secret`) — tag ``json:"hook_send_sms_secrets,omitzero"``: HookSendSMSSecrets corresponds to the "hook_send_sms_secrets" API field.
- `HookSendSMSURI` (`string`) — tag ``json:"hook_send_sms_uri,omitempty"``: HookSendSMSURI corresponds to the "hook_send_sms_uri" API field.
- `JWTExp` (`int64`) — tag ``json:"jwt_exp,omitempty"``: JWTExp corresponds to the "jwt_exp" API field.
- `MailerAllowUnverifiedEmailSignIns` (`bool`) — tag ``json:"mailer_allow_unverified_email_sign_ins,omitempty"``: MailerAllowUnverifiedEmailSignIns corresponds to the "mailer_allow_unverified_email_sign_ins" API field.
- `MailerAutoconfirm` (`bool`) — tag ``json:"mailer_autoconfirm,omitempty"``: MailerAutoconfirm corresponds to the "mailer_autoconfirm" API field.
- `MailerNotificationsEmailChangedEnabled` (`bool`) — tag ``json:"mailer_notifications_email_changed_enabled,omitempty"``: MailerNotificationsEmailChangedEnabled corresponds to the "mailer_notifications_email_changed_enabled" API field.
- `MailerNotificationsIdentityLinkedEnabled` (`bool`) — tag ``json:"mailer_notifications_identity_linked_enabled,omitempty"``: MailerNotificationsIdentityLinkedEnabled corresponds to the "mailer_notifications_identity_linked_enabled" API field.
- `MailerNotificationsIdentityUnlinkedEnabled` (`bool`) — tag ``json:"mailer_notifications_identity_unlinked_enabled,omitempty"``: MailerNotificationsIdentityUnlinkedEnabled corresponds to the "mailer_notifications_identity_unlinked_enabled" API field.
- `MailerNotificationsMFAFactorEnrolledEnabled` (`bool`) — tag ``json:"mailer_notifications_mfa_factor_enrolled_enabled,omitempty"``: MailerNotificationsMFAFactorEnrolledEnabled corresponds to the "mailer_notifications_mfa_factor_enrolled_enabled" API field.
- `MailerNotificationsMFAFactorUnenrolledEnabled` (`bool`) — tag ``json:"mailer_notifications_mfa_factor_unenrolled_enabled,omitempty"``: MailerNotificationsMFAFactorUnenrolledEnabled corresponds to the "mailer_notifications_mfa_factor_unenrolled_enabled" API field.
- `MailerNotificationsPasswordChangedEnabled` (`bool`) — tag ``json:"mailer_notifications_password_changed_enabled,omitempty"``: MailerNotificationsPasswordChangedEnabled corresponds to the "mailer_notifications_password_changed_enabled" API field.
- `MailerNotificationsPhoneChangedEnabled` (`bool`) — tag ``json:"mailer_notifications_phone_changed_enabled,omitempty"``: MailerNotificationsPhoneChangedEnabled corresponds to the "mailer_notifications_phone_changed_enabled" API field.
- `MailerOTPExp` (`int64`) — tag ``json:"mailer_otp_exp"``: MailerOTPExp corresponds to the "mailer_otp_exp" API field.
- `MailerOTPLength` (`int64`) — tag ``json:"mailer_otp_length,omitempty"``: MailerOTPLength corresponds to the "mailer_otp_length" API field.
- `MailerSecureEmailChangeEnabled` (`bool`) — tag ``json:"mailer_secure_email_change_enabled,omitempty"``: MailerSecureEmailChangeEnabled corresponds to the "mailer_secure_email_change_enabled" API field.
- `MailerSubjectsConfirmation` (`string`) — tag ``json:"mailer_subjects_confirmation,omitempty"``: MailerSubjectsConfirmation corresponds to the "mailer_subjects_confirmation" API field.
- `MailerSubjectsEmailChange` (`string`) — tag ``json:"mailer_subjects_email_change,omitempty"``: MailerSubjectsEmailChange corresponds to the "mailer_subjects_email_change" API field.
- `MailerSubjectsEmailChangedNotification` (`string`) — tag ``json:"mailer_subjects_email_changed_notification,omitempty"``: MailerSubjectsEmailChangedNotification corresponds to the "mailer_subjects_email_changed_notification" API field.
- `MailerSubjectsIdentityLinkedNotification` (`string`) — tag ``json:"mailer_subjects_identity_linked_notification,omitempty"``: MailerSubjectsIdentityLinkedNotification corresponds to the "mailer_subjects_identity_linked_notification" API field.
- `MailerSubjectsIdentityUnlinkedNotification` (`string`) — tag ``json:"mailer_subjects_identity_unlinked_notification,omitempty"``: MailerSubjectsIdentityUnlinkedNotification corresponds to the "mailer_subjects_identity_unlinked_notification" API field.
- `MailerSubjectsInvite` (`string`) — tag ``json:"mailer_subjects_invite,omitempty"``: MailerSubjectsInvite corresponds to the "mailer_subjects_invite" API field.
- `MailerSubjectsMagicLink` (`string`) — tag ``json:"mailer_subjects_magic_link,omitempty"``: MailerSubjectsMagicLink corresponds to the "mailer_subjects_magic_link" API field.
- `MailerSubjectsMFAFactorEnrolledNotification` (`string`) — tag ``json:"mailer_subjects_mfa_factor_enrolled_notification,omitempty"``: MailerSubjectsMFAFactorEnrolledNotification corresponds to the "mailer_subjects_mfa_factor_enrolled_notification" API field.
- `MailerSubjectsMFAFactorUnenrolledNotification` (`string`) — tag ``json:"mailer_subjects_mfa_factor_unenrolled_notification,omitempty"``: MailerSubjectsMFAFactorUnenrolledNotification corresponds to the "mailer_subjects_mfa_factor_unenrolled_notification" API field.
- `MailerSubjectsPasswordChangedNotification` (`string`) — tag ``json:"mailer_subjects_password_changed_notification,omitempty"``: MailerSubjectsPasswordChangedNotification corresponds to the "mailer_subjects_password_changed_notification" API field.
- `MailerSubjectsPhoneChangedNotification` (`string`) — tag ``json:"mailer_subjects_phone_changed_notification,omitempty"``: MailerSubjectsPhoneChangedNotification corresponds to the "mailer_subjects_phone_changed_notification" API field.
- `MailerSubjectsReauthentication` (`string`) — tag ``json:"mailer_subjects_reauthentication,omitempty"``: MailerSubjectsReauthentication corresponds to the "mailer_subjects_reauthentication" API field.
- `MailerSubjectsRecovery` (`string`) — tag ``json:"mailer_subjects_recovery,omitempty"``: MailerSubjectsRecovery corresponds to the "mailer_subjects_recovery" API field.
- `MailerTemplatesConfirmationContent` (`string`) — tag ``json:"mailer_templates_confirmation_content,omitempty"``: MailerTemplatesConfirmationContent corresponds to the "mailer_templates_confirmation_content" API field.
- `MailerTemplatesEmailChangeContent` (`string`) — tag ``json:"mailer_templates_email_change_content,omitempty"``: MailerTemplatesEmailChangeContent corresponds to the "mailer_templates_email_change_content" API field.
- `MailerTemplatesEmailChangedNotificationContent` (`string`) — tag ``json:"mailer_templates_email_changed_notification_content,omitempty"``: MailerTemplatesEmailChangedNotificationContent corresponds to the "mailer_templates_email_changed_notification_content" API field.
- `MailerTemplatesIdentityLinkedNotificationContent` (`string`) — tag ``json:"mailer_templates_identity_linked_notification_content,omitempty"``: MailerTemplatesIdentityLinkedNotificationContent corresponds to the "mailer_templates_identity_linked_notification_content" API field.
- `MailerTemplatesIdentityUnlinkedNotificationContent` (`string`) — tag ``json:"mailer_templates_identity_unlinked_notification_content,omitempty"``: MailerTemplatesIdentityUnlinkedNotificationContent corresponds to the "mailer_templates_identity_unlinked_notification_content" API field.
- `MailerTemplatesInviteContent` (`string`) — tag ``json:"mailer_templates_invite_content,omitempty"``: MailerTemplatesInviteContent corresponds to the "mailer_templates_invite_content" API field.
- `MailerTemplatesMagicLinkContent` (`string`) — tag ``json:"mailer_templates_magic_link_content,omitempty"``: MailerTemplatesMagicLinkContent corresponds to the "mailer_templates_magic_link_content" API field.
- `MailerTemplatesMFAFactorEnrolledNotificationContent` (`string`) — tag ``json:"mailer_templates_mfa_factor_enrolled_notification_content,omitempty"``: MailerTemplatesMFAFactorEnrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_enrolled_notification_content" API field.
- `MailerTemplatesMFAFactorUnenrolledNotificationContent` (`string`) — tag ``json:"mailer_templates_mfa_factor_unenrolled_notification_content,omitempty"``: MailerTemplatesMFAFactorUnenrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_unenrolled_notification_content" API field.
- `MailerTemplatesPasswordChangedNotificationContent` (`string`) — tag ``json:"mailer_templates_password_changed_notification_content,omitempty"``: MailerTemplatesPasswordChangedNotificationContent corresponds to the "mailer_templates_password_changed_notification_content" API field.
- `MailerTemplatesPhoneChangedNotificationContent` (`string`) — tag ``json:"mailer_templates_phone_changed_notification_content,omitempty"``: MailerTemplatesPhoneChangedNotificationContent corresponds to the "mailer_templates_phone_changed_notification_content" API field.
- `MailerTemplatesReauthenticationContent` (`string`) — tag ``json:"mailer_templates_reauthentication_content,omitempty"``: MailerTemplatesReauthenticationContent corresponds to the "mailer_templates_reauthentication_content" API field.
- `MailerTemplatesRecoveryContent` (`string`) — tag ``json:"mailer_templates_recovery_content,omitempty"``: MailerTemplatesRecoveryContent corresponds to the "mailer_templates_recovery_content" API field.
- `MFAMaxEnrolledFactors` (`int64`) — tag ``json:"mfa_max_enrolled_factors,omitempty"``: MFAMaxEnrolledFactors corresponds to the "mfa_max_enrolled_factors" API field.
- `MFAPhoneEnrollEnabled` (`bool`) — tag ``json:"mfa_phone_enroll_enabled,omitempty"``: MFAPhoneEnrollEnabled corresponds to the "mfa_phone_enroll_enabled" API field.
- `MFAPhoneMaxFrequency` (`int64`) — tag ``json:"mfa_phone_max_frequency,omitempty"``: MFAPhoneMaxFrequency corresponds to the "mfa_phone_max_frequency" API field.
- `MFAPhoneOTPLength` (`int64`) — tag ``json:"mfa_phone_otp_length"``: MFAPhoneOTPLength corresponds to the "mfa_phone_otp_length" API field.
- `MFAPhoneTemplate` (`string`) — tag ``json:"mfa_phone_template,omitempty"``: MFAPhoneTemplate corresponds to the "mfa_phone_template" API field.
- `MFAPhoneVerifyEnabled` (`bool`) — tag ``json:"mfa_phone_verify_enabled,omitempty"``: MFAPhoneVerifyEnabled corresponds to the "mfa_phone_verify_enabled" API field.
- `MFATOTPEnrollEnabled` (`bool`) — tag ``json:"mfa_totp_enroll_enabled,omitempty"``: MFATOTPEnrollEnabled corresponds to the "mfa_totp_enroll_enabled" API field.
- `MFATOTPVerifyEnabled` (`bool`) — tag ``json:"mfa_totp_verify_enabled,omitempty"``: MFATOTPVerifyEnabled corresponds to the "mfa_totp_verify_enabled" API field.
- `MFAWebAuthnEnrollEnabled` (`bool`) — tag ``json:"mfa_web_authn_enroll_enabled,omitempty"``: MFAWebAuthnEnrollEnabled corresponds to the "mfa_web_authn_enroll_enabled" API field.
- `MFAWebAuthnVerifyEnabled` (`bool`) — tag ``json:"mfa_web_authn_verify_enabled,omitempty"``: MFAWebAuthnVerifyEnabled corresponds to the "mfa_web_authn_verify_enabled" API field.
- `NimbusOAUTHClientID` (`string`) — tag ``json:"nimbus_oauth_client_id,omitempty"``: NimbusOAUTHClientID corresponds to the "nimbus_oauth_client_id" API field.
- `NimbusOAUTHClientSecret` (`Secret`) — tag ``json:"nimbus_oauth_client_secret,omitzero"``: NimbusOAUTHClientSecret corresponds to the "nimbus_oauth_client_secret" API field.
- `NimbusOAUTHEmailOptional` (`bool`) — tag ``json:"nimbus_oauth_email_optional,omitempty"``: NimbusOAUTHEmailOptional corresponds to the "nimbus_oauth_email_optional" API field.
- `OAUTHServerAllowDynamicRegistration` (`bool`) — tag ``json:"oauth_server_allow_dynamic_registration"``: OAUTHServerAllowDynamicRegistration corresponds to the "oauth_server_allow_dynamic_registration" API field.
- `OAUTHServerAuthorizationPath` (`string`) — tag ``json:"oauth_server_authorization_path,omitempty"``: OAUTHServerAuthorizationPath corresponds to the "oauth_server_authorization_path" API field.
- `OAUTHServerEnabled` (`bool`) — tag ``json:"oauth_server_enabled"``: OAUTHServerEnabled corresponds to the "oauth_server_enabled" API field.
- `PasskeyEnabled` (`bool`) — tag ``json:"passkey_enabled"``: PasskeyEnabled corresponds to the "passkey_enabled" API field.
- `PasswordHibpEnabled` (`bool`) — tag ``json:"password_hibp_enabled,omitempty"``: PasswordHibpEnabled corresponds to the "password_hibp_enabled" API field.
- `PasswordMinLength` (`int64`) — tag ``json:"password_min_length,omitempty"``: PasswordMinLength corresponds to the "password_min_length" API field.
- `PasswordRequiredCharacters` (`string`) — tag ``json:"password_required_characters,omitempty"``: PasswordRequiredCharacters corresponds to the "password_required_characters" API field.
- `RateLimitAnonymousUsers` (`int64`) — tag ``json:"rate_limit_anonymous_users,omitempty"``: RateLimitAnonymousUsers corresponds to the "rate_limit_anonymous_users" API field.
- `RateLimitEmailSent` (`int64`) — tag ``json:"rate_limit_email_sent,omitempty"``: RateLimitEmailSent corresponds to the "rate_limit_email_sent" API field.
- `RateLimitOTP` (`int64`) — tag ``json:"rate_limit_otp,omitempty"``: RateLimitOTP corresponds to the "rate_limit_otp" API field.
- `RateLimitSMSSent` (`int64`) — tag ``json:"rate_limit_sms_sent,omitempty"``: RateLimitSMSSent corresponds to the "rate_limit_sms_sent" API field.
- `RateLimitTokenRefresh` (`int64`) — tag ``json:"rate_limit_token_refresh,omitempty"``: RateLimitTokenRefresh corresponds to the "rate_limit_token_refresh" API field.
- `RateLimitVerify` (`int64`) — tag ``json:"rate_limit_verify,omitempty"``: RateLimitVerify corresponds to the "rate_limit_verify" API field.
- `RateLimitWeb3` (`int64`) — tag ``json:"rate_limit_web3,omitempty"``: RateLimitWeb3 corresponds to the "rate_limit_web3" API field.
- `RefreshTokenRotationEnabled` (`bool`) — tag ``json:"refresh_token_rotation_enabled,omitempty"``: RefreshTokenRotationEnabled corresponds to the "refresh_token_rotation_enabled" API field.
- `SAMLAllowEncryptedAssertions` (`bool`) — tag ``json:"saml_allow_encrypted_assertions,omitempty"``: SAMLAllowEncryptedAssertions corresponds to the "saml_allow_encrypted_assertions" API field.
- `SAMLEnabled` (`bool`) — tag ``json:"saml_enabled,omitempty"``: SAMLEnabled corresponds to the "saml_enabled" API field.
- `SAMLExternalURL` (`string`) — tag ``json:"saml_external_url,omitempty"``: SAMLExternalURL corresponds to the "saml_external_url" API field.
- `SecurityCaptchaEnabled` (`bool`) — tag ``json:"security_captcha_enabled,omitempty"``: SecurityCaptchaEnabled corresponds to the "security_captcha_enabled" API field.
- `SecurityCaptchaProvider` (`string`) — tag ``json:"security_captcha_provider,omitempty"``: SecurityCaptchaProvider corresponds to the "security_captcha_provider" API field.
- `SecurityCaptchaSecret` (`Secret`) — tag ``json:"security_captcha_secret,omitzero"``: SecurityCaptchaSecret corresponds to the "security_captcha_secret" API field.
- `SecurityManualLinkingEnabled` (`bool`) — tag ``json:"security_manual_linking_enabled,omitempty"``: SecurityManualLinkingEnabled corresponds to the "security_manual_linking_enabled" API field.
- `SecurityRefreshTokenReuseInterval` (`int64`) — tag ``json:"security_refresh_token_reuse_interval,omitempty"``: SecurityRefreshTokenReuseInterval corresponds to the "security_refresh_token_reuse_interval" API field.
- `SecuritySbForwardedForEnabled` (`bool`) — tag ``json:"security_sb_forwarded_for_enabled,omitempty"``: SecuritySbForwardedForEnabled corresponds to the "security_sb_forwarded_for_enabled" API field.
- `SecurityUpdatePasswordRequireCurrentPassword` (`bool`) — tag ``json:"security_update_password_require_current_password,omitempty"``: SecurityUpdatePasswordRequireCurrentPassword corresponds to the "security_update_password_require_current_password" API field.
- `SecurityUpdatePasswordRequireReauthentication` (`bool`) — tag ``json:"security_update_password_require_reauthentication,omitempty"``: SecurityUpdatePasswordRequireReauthentication corresponds to the "security_update_password_require_reauthentication" API field.
- `SessionsInactivityTimeout` (`float64`) — tag ``json:"sessions_inactivity_timeout,omitempty"``: SessionsInactivityTimeout corresponds to the "sessions_inactivity_timeout" API field.
- `SessionsSinglePerUser` (`bool`) — tag ``json:"sessions_single_per_user,omitempty"``: SessionsSinglePerUser corresponds to the "sessions_single_per_user" API field.
- `SessionsTags` (`string`) — tag ``json:"sessions_tags,omitempty"``: SessionsTags corresponds to the "sessions_tags" API field.
- `SessionsTimebox` (`float64`) — tag ``json:"sessions_timebox,omitempty"``: SessionsTimebox corresponds to the "sessions_timebox" API field.
- `SiteURL` (`string`) — tag ``json:"site_url,omitempty"``: SiteURL corresponds to the "site_url" API field.
- `SMSAutoconfirm` (`bool`) — tag ``json:"sms_autoconfirm,omitempty"``: SMSAutoconfirm corresponds to the "sms_autoconfirm" API field.
- `SMSMaxFrequency` (`int64`) — tag ``json:"sms_max_frequency,omitempty"``: SMSMaxFrequency corresponds to the "sms_max_frequency" API field.
- `SMSMessagebirdAccessKey` (`Secret`) — tag ``json:"sms_messagebird_access_key,omitzero"``: SMSMessagebirdAccessKey corresponds to the "sms_messagebird_access_key" API field.
- `SMSMessagebirdOriginator` (`string`) — tag ``json:"sms_messagebird_originator,omitempty"``: SMSMessagebirdOriginator corresponds to the "sms_messagebird_originator" API field.
- `SMSOTPExp` (`int64`) — tag ``json:"sms_otp_exp,omitempty"``: SMSOTPExp corresponds to the "sms_otp_exp" API field.
- `SMSOTPLength` (`int64`) — tag ``json:"sms_otp_length"``: SMSOTPLength corresponds to the "sms_otp_length" API field.
- `SMSProvider` (`string`) — tag ``json:"sms_provider,omitempty"``: SMSProvider corresponds to the "sms_provider" API field.
- `SMSTemplate` (`string`) — tag ``json:"sms_template,omitempty"``: SMSTemplate corresponds to the "sms_template" API field.
- `SMSTestOTP` (`string`) — tag ``json:"sms_test_otp,omitempty"``: SMSTestOTP corresponds to the "sms_test_otp" API field.
- `SMSTestOTPValidUntil` (`string`) — tag ``json:"sms_test_otp_valid_until,omitempty"``: SMSTestOTPValidUntil corresponds to the "sms_test_otp_valid_until" API field.
- `SMSTextlocalAPIKey` (`Secret`) — tag ``json:"sms_textlocal_api_key,omitzero"``: SMSTextlocalAPIKey corresponds to the "sms_textlocal_api_key" API field.
- `SMSTextlocalSender` (`string`) — tag ``json:"sms_textlocal_sender,omitempty"``: SMSTextlocalSender corresponds to the "sms_textlocal_sender" API field.
- `SMSTwilioAccountSid` (`string`) — tag ``json:"sms_twilio_account_sid,omitempty"``: SMSTwilioAccountSid corresponds to the "sms_twilio_account_sid" API field.
- `SMSTwilioAuthToken` (`Secret`) — tag ``json:"sms_twilio_auth_token,omitzero"``: SMSTwilioAuthToken corresponds to the "sms_twilio_auth_token" API field.
- `SMSTwilioContentSid` (`string`) — tag ``json:"sms_twilio_content_sid,omitempty"``: SMSTwilioContentSid corresponds to the "sms_twilio_content_sid" API field.
- `SMSTwilioMessageServiceSid` (`string`) — tag ``json:"sms_twilio_message_service_sid,omitempty"``: SMSTwilioMessageServiceSid corresponds to the "sms_twilio_message_service_sid" API field.
- `SMSTwilioVerifyAccountSid` (`string`) — tag ``json:"sms_twilio_verify_account_sid,omitempty"``: SMSTwilioVerifyAccountSid corresponds to the "sms_twilio_verify_account_sid" API field.
- `SMSTwilioVerifyAuthToken` (`Secret`) — tag ``json:"sms_twilio_verify_auth_token,omitzero"``: SMSTwilioVerifyAuthToken corresponds to the "sms_twilio_verify_auth_token" API field.
- `SMSTwilioVerifyMessageServiceSid` (`string`) — tag ``json:"sms_twilio_verify_message_service_sid,omitempty"``: SMSTwilioVerifyMessageServiceSid corresponds to the "sms_twilio_verify_message_service_sid" API field.
- `SMSVonageAPIKey` (`Secret`) — tag ``json:"sms_vonage_api_key,omitzero"``: SMSVonageAPIKey corresponds to the "sms_vonage_api_key" API field.
- `SMSVonageAPISecret` (`Secret`) — tag ``json:"sms_vonage_api_secret,omitzero"``: SMSVonageAPISecret corresponds to the "sms_vonage_api_secret" API field.
- `SMSVonageFrom` (`string`) — tag ``json:"sms_vonage_from,omitempty"``: SMSVonageFrom corresponds to the "sms_vonage_from" API field.
- `SMTPAdminEmail` (`string`) — tag ``json:"smtp_admin_email,omitempty"``: SMTPAdminEmail corresponds to the "smtp_admin_email" API field.
- `SMTPHost` (`string`) — tag ``json:"smtp_host,omitempty"``: SMTPHost corresponds to the "smtp_host" API field.
- `SMTPMaxFrequency` (`int64`) — tag ``json:"smtp_max_frequency,omitempty"``: SMTPMaxFrequency corresponds to the "smtp_max_frequency" API field.
- `SMTPPass` (`Secret`) — tag ``json:"smtp_pass,omitzero"``: SMTPPass corresponds to the "smtp_pass" API field.
- `SMTPPort` (`string`) — tag ``json:"smtp_port,omitempty"``: SMTPPort corresponds to the "smtp_port" API field.
- `SMTPSenderName` (`string`) — tag ``json:"smtp_sender_name,omitempty"``: SMTPSenderName corresponds to the "smtp_sender_name" API field.
- `SMTPUser` (`string`) — tag ``json:"smtp_user,omitempty"``: SMTPUser corresponds to the "smtp_user" API field.
- `URIAllowList` (`string`) — tag ``json:"uri_allow_list,omitempty"``: URIAllowList corresponds to the "uri_allow_list" API field.
- `WebauthnRpDisplayName` (`string`) — tag ``json:"webauthn_rp_display_name,omitempty"``: WebauthnRpDisplayName corresponds to the "webauthn_rp_display_name" API field.
- `WebauthnRpID` (`string`) — tag ``json:"webauthn_rp_id,omitempty"``: WebauthnRpID corresponds to the "webauthn_rp_id" API field.
- `WebauthnRpOrigins` (`string`) — tag ``json:"webauthn_rp_origins,omitempty"``: WebauthnRpOrigins corresponds to the "webauthn_rp_origins" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x AuthConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes AuthConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *AuthConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes AuthConfigResponse while preserving unknown fields in Extra.

#### `type AuthConfigService` (struct)

```go
type AuthConfigService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

AuthConfigService provides Auth operations on the Supabase Management API.

**Métodos:**

```go
func (s *AuthConfigService) CreateLegacySigningKey(ctx context.Context, ref string) (*SigningKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*SigningKeyResponse`, `*Response`, `error`

CreateLegacySigningKey calls POST /v1/projects/{ref}/config/auth/signing-keys/legacy: Set up the project's existing JWT secret as an in_use JWT signing key. This endpoint will be removed in the future always check for HTTP 404 Not Found..

```go
func (s *AuthConfigService) CreateProjectSigningKey(ctx context.Context, ref string, body CreateSigningKeyBody) (*SigningKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body CreateSigningKeyBody`
- **Retornos:** `*SigningKeyResponse`, `*Response`, `error`

CreateProjectSigningKey calls POST /v1/projects/{ref}/config/auth/signing-keys: Create a new signing key for the project in standby status.

```go
func (s *AuthConfigService) CreateProjectTPAIntegration(ctx context.Context, ref string, body CreateThirdPartyAuthBody) (*ThirdPartyAuth, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body CreateThirdPartyAuthBody`
- **Retornos:** `*ThirdPartyAuth`, `*Response`, `error`

CreateProjectTPAIntegration calls POST /v1/projects/{ref}/config/auth/third-party-auth: Creates a new third-party auth integration.

```go
func (s *AuthConfigService) CreateSSOProvider(ctx context.Context, ref string, body CreateProviderBody) (*CreateProviderResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body CreateProviderBody`
- **Retornos:** `*CreateProviderResponse`, `*Response`, `error`

CreateSSOProvider calls POST /v1/projects/{ref}/config/auth/sso/providers: Creates a new SSO provider.

```go
func (s *AuthConfigService) DeleteProjectTPAIntegration(ctx context.Context, ref string, tPAID string) (*ThirdPartyAuth, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `tPAID string`
- **Retornos:** `*ThirdPartyAuth`, `*Response`, `error`

DeleteProjectTPAIntegration calls DELETE /v1/projects/{ref}/config/auth/third-party-auth/{tpa_id}: Removes a third-party auth integration.

```go
func (s *AuthConfigService) DeleteSSOProvider(ctx context.Context, ref string, providerID string) (*DeleteProviderResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `providerID string`
- **Retornos:** `*DeleteProviderResponse`, `*Response`, `error`

DeleteSSOProvider calls DELETE /v1/projects/{ref}/config/auth/sso/providers/{provider_id}: Removes a SSO provider by its UUID.

```go
func (s *AuthConfigService) GetAuthServiceConfig(ctx context.Context, ref string) (*AuthConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*AuthConfigResponse`, `*Response`, `error`

GetAuthServiceConfig calls GET /v1/projects/{ref}/config/auth: Gets project's auth config.

```go
func (s *AuthConfigService) GetLegacySigningKey(ctx context.Context, ref string) (*SigningKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*SigningKeyResponse`, `*Response`, `error`

GetLegacySigningKey calls GET /v1/projects/{ref}/config/auth/signing-keys/legacy: Get the signing key information for the JWT secret imported as signing key for this project. This endpoint will be removed in the future, check for HTTP 404 Not Found..

```go
func (s *AuthConfigService) GetProjectSigningKey(ctx context.Context, iD string, ref string) (*SigningKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `iD string`, `ref string`
- **Retornos:** `*SigningKeyResponse`, `*Response`, `error`

GetProjectSigningKey calls GET /v1/projects/{ref}/config/auth/signing-keys/{id}: Get information about a signing key.

```go
func (s *AuthConfigService) GetProjectSigningKeys(ctx context.Context, ref string) (*SigningKeysResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*SigningKeysResponse`, `*Response`, `error`

GetProjectSigningKeys calls GET /v1/projects/{ref}/config/auth/signing-keys: List all signing keys for the project.

```go
func (s *AuthConfigService) GetProjectTPAIntegration(ctx context.Context, ref string, tPAID string) (*ThirdPartyAuth, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `tPAID string`
- **Retornos:** `*ThirdPartyAuth`, `*Response`, `error`

GetProjectTPAIntegration calls GET /v1/projects/{ref}/config/auth/third-party-auth/{tpa_id}: Get a third-party integration.

```go
func (s *AuthConfigService) GetSSOProvider(ctx context.Context, ref string, providerID string) (*GetProviderResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `providerID string`
- **Retornos:** `*GetProviderResponse`, `*Response`, `error`

GetSSOProvider calls GET /v1/projects/{ref}/config/auth/sso/providers/{provider_id}: Gets a SSO provider by its UUID.

```go
func (s *AuthConfigService) ListProjectTPAIntegrations(ctx context.Context, ref string) ([]ThirdPartyAuth, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `[]ThirdPartyAuth`, `*Response`, `error`

ListProjectTPAIntegrations calls GET /v1/projects/{ref}/config/auth/third-party-auth: Lists all third-party auth integrations.

```go
func (s *AuthConfigService) ListSSOProvider(ctx context.Context, ref string) (*ListProvidersResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*ListProvidersResponse`, `*Response`, `error`

ListSSOProvider calls GET /v1/projects/{ref}/config/auth/sso/providers: Lists all SSO providers.

```go
func (s *AuthConfigService) RemoveProjectSigningKey(ctx context.Context, iD string, ref string) (*SigningKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `iD string`, `ref string`
- **Retornos:** `*SigningKeyResponse`, `*Response`, `error`

RemoveProjectSigningKey calls DELETE /v1/projects/{ref}/config/auth/signing-keys/{id}: Remove a signing key from a project. Only possible if the key has been in revoked status for a while..

```go
func (s *AuthConfigService) UpdateAuthServiceConfig(ctx context.Context, ref string, body UpdateAuthConfigBody) (*AuthConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdateAuthConfigBody`
- **Retornos:** `*AuthConfigResponse`, `*Response`, `error`

UpdateAuthServiceConfig calls PATCH /v1/projects/{ref}/config/auth: Updates a project's auth config.

```go
func (s *AuthConfigService) UpdateProjectSigningKey(ctx context.Context, iD string, ref string, body UpdateSigningKeyBody) (*SigningKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `iD string`, `ref string`, `body UpdateSigningKeyBody`
- **Retornos:** `*SigningKeyResponse`, `*Response`, `error`

UpdateProjectSigningKey calls PATCH /v1/projects/{ref}/config/auth/signing-keys/{id}: Update a signing key, mainly its status.

```go
func (s *AuthConfigService) UpdateSSOProvider(ctx context.Context, ref string, providerID string, body UpdateProviderBody) (*UpdateProviderResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `providerID string`, `body UpdateProviderBody`
- **Retornos:** `*UpdateProviderResponse`, `*Response`, `error`

UpdateSSOProvider calls PUT /v1/projects/{ref}/config/auth/sso/providers/{provider_id}: Updates a SSO provider by its UUID.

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

#### `type AuthorizeJITAccessBody` (struct)

```go
type AuthorizeJITAccessBody struct {
	// Rhost corresponds to the "rhost" API field.
	Rhost json.RawMessage `json:"rhost"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}
```

AuthorizeJITAccessBody represents the AuthorizeJitAccessBody payload in the Supabase Management API.

**Campos:**

- `Rhost` (`json.RawMessage`) — tag ``json:"rhost"``: Rhost corresponds to the "rhost" API field.
- `Role` (`string`) — tag ``json:"role"``: Role corresponds to the "role" API field.

#### `type BackupScheduleResponse` (struct)

```go
type BackupScheduleResponse struct {
	// ScheduleFor is time of day to schedule daily backups, in UTC. Format: HH:MM:SS.
	ScheduleFor string `json:"schedule_for"`
	// UpdatedAt is timestamp of when the backup schedule was last updated.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BackupScheduleResponse represents the V1BackupScheduleResponse_Output payload in the Supabase Management API.

**Campos:**

- `ScheduleFor` (`string`) — tag ``json:"schedule_for"``: ScheduleFor is time of day to schedule daily backups, in UTC. Format: HH:MM:SS.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt is timestamp of when the backup schedule was last updated.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x BackupScheduleResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes BackupScheduleResponse merged with any unknown fields preserved in Extra.

```go
func (x *BackupScheduleResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes BackupScheduleResponse while preserving unknown fields in Extra.

#### `type BackupsResponse` (struct)

```go
type BackupsResponse struct {
	// Backups corresponds to the "backups" API field.
	Backups []BackupsResponseBackupsItem `json:"backups"`
	// PhysicalBackupData corresponds to the "physical_backup_data" API field.
	PhysicalBackupData BackupsResponsePhysicalBackupData `json:"physical_backup_data"`
	// PITREnabled corresponds to the "pitr_enabled" API field.
	PITREnabled bool `json:"pitr_enabled"`
	// Region corresponds to the "region" API field.
	Region string `json:"region"`
	// WalgEnabled corresponds to the "walg_enabled" API field.
	WalgEnabled bool `json:"walg_enabled"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BackupsResponse represents the V1BackupsResponse_Output payload in the Supabase Management API.

**Campos:**

- `Backups` (`[]BackupsResponseBackupsItem`) — tag ``json:"backups"``: Backups corresponds to the "backups" API field.
- `PhysicalBackupData` (`BackupsResponsePhysicalBackupData`) — tag ``json:"physical_backup_data"``: PhysicalBackupData corresponds to the "physical_backup_data" API field.
- `PITREnabled` (`bool`) — tag ``json:"pitr_enabled"``: PITREnabled corresponds to the "pitr_enabled" API field.
- `Region` (`string`) — tag ``json:"region"``: Region corresponds to the "region" API field.
- `WalgEnabled` (`bool`) — tag ``json:"walg_enabled"``: WalgEnabled corresponds to the "walg_enabled" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x BackupsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes BackupsResponse merged with any unknown fields preserved in Extra.

```go
func (x *BackupsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes BackupsResponse while preserving unknown fields in Extra.

#### `type BackupsResponseBackupsItem` (struct)

```go
type BackupsResponseBackupsItem struct {
	// ID corresponds to the "id" API field.
	ID int64 `json:"id"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// IsPhysicalBackup corresponds to the "is_physical_backup" API field.
	IsPhysicalBackup bool `json:"is_physical_backup"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
}
```

BackupsResponseBackupsItem represents the BackupsResponse.backupsItem payload in the Supabase Management API.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `InsertedAt` (`string`) — tag ``json:"inserted_at"``: InsertedAt corresponds to the "inserted_at" API field.
- `IsPhysicalBackup` (`bool`) — tag ``json:"is_physical_backup"``: IsPhysicalBackup corresponds to the "is_physical_backup" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.

#### `type BackupsResponsePhysicalBackupData` (struct)

```go
type BackupsResponsePhysicalBackupData struct {
	// EarliestPhysicalBackupDateUnix corresponds to the "earliest_physical_backup_date_unix" API field.
	EarliestPhysicalBackupDateUnix int64 `json:"earliest_physical_backup_date_unix,omitempty"`
	// LatestPhysicalBackupDateUnix corresponds to the "latest_physical_backup_date_unix" API field.
	LatestPhysicalBackupDateUnix int64 `json:"latest_physical_backup_date_unix,omitempty"`
}
```

BackupsResponsePhysicalBackupData represents the BackupsResponse.physical_backup_data payload in the Supabase Management API.

**Campos:**

- `EarliestPhysicalBackupDateUnix` (`int64`) — tag ``json:"earliest_physical_backup_date_unix,omitempty"``: EarliestPhysicalBackupDateUnix corresponds to the "earliest_physical_backup_date_unix" API field.
- `LatestPhysicalBackupDateUnix` (`int64`) — tag ``json:"latest_physical_backup_date_unix,omitempty"``: LatestPhysicalBackupDateUnix corresponds to the "latest_physical_backup_date_unix" API field.

#### `type BillingService` (struct)

```go
type BillingService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

BillingService provides Billing operations on the Supabase Management API.

**Métodos:**

```go
func (s *BillingService) ApplyProjectAddon(ctx context.Context, ref string, body ApplyProjectAddonBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body ApplyProjectAddonBody`
- **Retornos:** `*Response`, `error`

ApplyProjectAddon calls PATCH /v1/projects/{ref}/billing/addons: Apply or update billing addons, including compute instance size.

```go
func (s *BillingService) ListProjectAddons(ctx context.Context, ref string) (*ListProjectAddonsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*ListProjectAddonsResponse`, `*Response`, `error`

ListProjectAddons calls GET /v1/projects/{ref}/billing/addons: List billing addons and compute instance selections.

```go
func (s *BillingService) RemoveProjectAddon(ctx context.Context, ref string, addonVariant string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `addonVariant string`
- **Retornos:** `*Response`, `error`

RemoveProjectAddon calls DELETE /v1/projects/{ref}/billing/addons/{addon_variant}: Remove billing addons or revert compute instance sizing.

#### `type BranchActionBody` (struct)

```go
type BranchActionBody struct {
	// MigrationVersion corresponds to the "migration_version" API field.
	MigrationVersion *string `json:"migration_version,omitempty"`
}
```

BranchActionBody represents the BranchActionBody payload in the Supabase Management API.

**Campos:**

- `MigrationVersion` (`*string`) — tag ``json:"migration_version,omitempty"``: MigrationVersion corresponds to the "migration_version" API field.

#### `type BranchDeleteResponse` (struct)

```go
type BranchDeleteResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BranchDeleteResponse represents the BranchDeleteResponse_Output payload in the Supabase Management API.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x BranchDeleteResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes BranchDeleteResponse merged with any unknown fields preserved in Extra.

```go
func (x *BranchDeleteResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes BranchDeleteResponse while preserving unknown fields in Extra.

#### `type BranchDetailResponse` (struct)

```go
type BranchDetailResponse struct {
	// DBHost corresponds to the "db_host" API field.
	DBHost string `json:"db_host"`
	// DBPass corresponds to the "db_pass" API field.
	DBPass Secret `json:"db_pass,omitzero"`
	// DBPort corresponds to the "db_port" API field.
	DBPort int64 `json:"db_port"`
	// DBUser corresponds to the "db_user" API field.
	DBUser string `json:"db_user,omitempty"`
	// JWTSecret corresponds to the "jwt_secret" API field.
	JWTSecret Secret `json:"jwt_secret,omitzero"`
	// PostgresEngine corresponds to the "postgres_engine" API field.
	PostgresEngine string `json:"postgres_engine"`
	// PostgresVersion corresponds to the "postgres_version" API field.
	PostgresVersion string `json:"postgres_version"`
	// Ref corresponds to the "ref" API field.
	Ref string `json:"ref"`
	// Region is region of the branch database.
	Region string `json:"region"`
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel string `json:"release_channel"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BranchDetailResponse represents the BranchDetailResponse_Output payload in the Supabase Management API.

**Campos:**

- `DBHost` (`string`) — tag ``json:"db_host"``: DBHost corresponds to the "db_host" API field.
- `DBPass` (`Secret`) — tag ``json:"db_pass,omitzero"``: DBPass corresponds to the "db_pass" API field.
- `DBPort` (`int64`) — tag ``json:"db_port"``: DBPort corresponds to the "db_port" API field.
- `DBUser` (`string`) — tag ``json:"db_user,omitempty"``: DBUser corresponds to the "db_user" API field.
- `JWTSecret` (`Secret`) — tag ``json:"jwt_secret,omitzero"``: JWTSecret corresponds to the "jwt_secret" API field.
- `PostgresEngine` (`string`) — tag ``json:"postgres_engine"``: PostgresEngine corresponds to the "postgres_engine" API field.
- `PostgresVersion` (`string`) — tag ``json:"postgres_version"``: PostgresVersion corresponds to the "postgres_version" API field.
- `Ref` (`string`) — tag ``json:"ref"``: Ref corresponds to the "ref" API field.
- `Region` (`string`) — tag ``json:"region"``: Region is region of the branch database.
- `ReleaseChannel` (`string`) — tag ``json:"release_channel"``: ReleaseChannel corresponds to the "release_channel" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x BranchDetailResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes BranchDetailResponse merged with any unknown fields preserved in Extra.

```go
func (x *BranchDetailResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes BranchDetailResponse while preserving unknown fields in Extra.

#### `type BranchResponse` (struct)

```go
type BranchResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// DeletionScheduledAt corresponds to the "deletion_scheduled_at" API field.
	DeletionScheduledAt string `json:"deletion_scheduled_at,omitempty"`
	// GitBranch corresponds to the "git_branch" API field.
	GitBranch string `json:"git_branch,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// IsDefault corresponds to the "is_default" API field.
	IsDefault bool `json:"is_default"`
	// LatestCheckRunID is this field is deprecated and will not be populated.
	LatestCheckRunID float64 `json:"latest_check_run_id,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// NotifyURL corresponds to the "notify_url" API field.
	NotifyURL string `json:"notify_url,omitempty"`
	// ParentProjectRef corresponds to the "parent_project_ref" API field.
	ParentProjectRef string `json:"parent_project_ref"`
	// Persistent corresponds to the "persistent" API field.
	Persistent bool `json:"persistent"`
	// PrNumber corresponds to the "pr_number" API field.
	PrNumber int64 `json:"pr_number,omitempty"`
	// PreviewProjectStatus corresponds to the "preview_project_status" API field.
	PreviewProjectStatus string `json:"preview_project_status,omitempty"`
	// ProjectRef corresponds to the "project_ref" API field.
	ProjectRef string `json:"project_ref"`
	// Region is region of the branch database.
	Region string `json:"region"`
	// ReviewRequestedAt corresponds to the "review_requested_at" API field.
	ReviewRequestedAt string `json:"review_requested_at,omitempty"`
	// Status is this field is deprecated. List action runs to get branch status instead.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// WithData corresponds to the "with_data" API field.
	WithData bool `json:"with_data"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BranchResponse represents the BranchResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `DeletionScheduledAt` (`string`) — tag ``json:"deletion_scheduled_at,omitempty"``: DeletionScheduledAt corresponds to the "deletion_scheduled_at" API field.
- `GitBranch` (`string`) — tag ``json:"git_branch,omitempty"``: GitBranch corresponds to the "git_branch" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `IsDefault` (`bool`) — tag ``json:"is_default"``: IsDefault corresponds to the "is_default" API field.
- `LatestCheckRunID` (`float64`) — tag ``json:"latest_check_run_id,omitempty"``: LatestCheckRunID is this field is deprecated and will not be populated.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `NotifyURL` (`string`) — tag ``json:"notify_url,omitempty"``: NotifyURL corresponds to the "notify_url" API field.
- `ParentProjectRef` (`string`) — tag ``json:"parent_project_ref"``: ParentProjectRef corresponds to the "parent_project_ref" API field.
- `Persistent` (`bool`) — tag ``json:"persistent"``: Persistent corresponds to the "persistent" API field.
- `PrNumber` (`int64`) — tag ``json:"pr_number,omitempty"``: PrNumber corresponds to the "pr_number" API field.
- `PreviewProjectStatus` (`string`) — tag ``json:"preview_project_status,omitempty"``: PreviewProjectStatus corresponds to the "preview_project_status" API field.
- `ProjectRef` (`string`) — tag ``json:"project_ref"``: ProjectRef corresponds to the "project_ref" API field.
- `Region` (`string`) — tag ``json:"region"``: Region is region of the branch database.
- `ReviewRequestedAt` (`string`) — tag ``json:"review_requested_at,omitempty"``: ReviewRequestedAt corresponds to the "review_requested_at" API field.
- `Status` (`string`) — tag ``json:"status"``: Status is this field is deprecated. List action runs to get branch status instead.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `WithData` (`bool`) — tag ``json:"with_data"``: WithData corresponds to the "with_data" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x BranchResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes BranchResponse merged with any unknown fields preserved in Extra.

```go
func (x *BranchResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes BranchResponse while preserving unknown fields in Extra.

#### `type BranchRestoreResponse` (struct)

```go
type BranchRestoreResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BranchRestoreResponse represents the BranchRestoreResponse_Output payload in the Supabase Management API.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x BranchRestoreResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes BranchRestoreResponse merged with any unknown fields preserved in Extra.

```go
func (x *BranchRestoreResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes BranchRestoreResponse while preserving unknown fields in Extra.

#### `type BranchUpdateResponse` (struct)

```go
type BranchUpdateResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// WorkflowRunID corresponds to the "workflow_run_id" API field.
	WorkflowRunID string `json:"workflow_run_id"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BranchUpdateResponse represents the BranchUpdateResponse_Output payload in the Supabase Management API.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.
- `WorkflowRunID` (`string`) — tag ``json:"workflow_run_id"``: WorkflowRunID corresponds to the "workflow_run_id" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x BranchUpdateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes BranchUpdateResponse merged with any unknown fields preserved in Extra.

```go
func (x *BranchUpdateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes BranchUpdateResponse while preserving unknown fields in Extra.

#### `type BranchesDeleteBranchParams` (struct)

```go
type BranchesDeleteBranchParams struct {
	// Force sets the "force" query parameter: If set to false, schedule deletion with 1-hour grace period (only when soft deletion is enabled).
	Force string
}
```

BranchesDeleteBranchParams holds query parameters for [BranchesService.DeleteBranch].

**Campos:**

- `Force` (`string`): Force sets the "force" query parameter: If set to false, schedule deletion with 1-hour grace period (only when soft deletion is enabled).

#### `type BranchesDiffBranchParams` (struct)

```go
type BranchesDiffBranchParams struct {
	// IncludedSchemas sets the "included_schemas" query parameter.
	IncludedSchemas string
	// Pgdelta sets the "pgdelta" query parameter: Use pg-delta instead of Migra for diffing when true. Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Pgdelta string
}
```

BranchesDiffBranchParams holds query parameters for [BranchesService.DiffBranch].

**Campos:**

- `IncludedSchemas` (`string`): IncludedSchemas sets the "included_schemas" query parameter.
- `Pgdelta` (`string`): Pgdelta sets the "pgdelta" query parameter: Use pg-delta instead of Migra for diffing when true. Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.

#### `type BranchesListActionRunsParams` (struct)

```go
type BranchesListActionRunsParams struct {
	// Offset sets the "offset" query parameter.
	Offset *float64
	// Limit sets the "limit" query parameter.
	Limit *float64
}
```

BranchesListActionRunsParams holds query parameters for [BranchesService.ListActionRuns].

**Campos:**

- `Offset` (`*float64`): Offset sets the "offset" query parameter.
- `Limit` (`*float64`): Limit sets the "limit" query parameter.

#### `type BranchesService` (struct)

```go
type BranchesService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

BranchesService provides Environments operations on the Supabase Management API.

**Métodos:**

```go
func (s *BranchesService) CountActionRuns(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

CountActionRuns calls HEAD /v1/projects/{ref}/actions: Count the number of action runs.

```go
func (s *BranchesService) CreateBranch(ctx context.Context, ref string, body CreateBranchBody) (*BranchResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body CreateBranchBody`
- **Retornos:** `*BranchResponse`, `*Response`, `error`

CreateBranch calls POST /v1/projects/{ref}/branches: Create a database branch.

```go
func (s *BranchesService) DeleteBranch(ctx context.Context, branchIDOrRef string, params *BranchesDeleteBranchParams) (*BranchDeleteResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `branchIDOrRef string`, `params *BranchesDeleteBranchParams`
- **Retornos:** `*BranchDeleteResponse`, `*Response`, `error`

DeleteBranch calls DELETE /v1/branches/{branch_id_or_ref}: Delete a database branch.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *BranchesService) DiffBranch(ctx context.Context, branchIDOrRef string, params *BranchesDiffBranchParams) (string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `branchIDOrRef string`, `params *BranchesDiffBranchParams`
- **Retornos:** `string`, `*Response`, `error`

DiffBranch calls GET /v1/branches/{branch_id_or_ref}/diff: Diffs a database branch.

```go
func (s *BranchesService) DisablePreviewBranching(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

DisablePreviewBranching calls DELETE /v1/projects/{ref}/branches: Disables preview branching.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *BranchesService) GetActionRun(ctx context.Context, ref string, runID string) (*ActionRunResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `runID string`
- **Retornos:** `*ActionRunResponse`, `*Response`, `error`

GetActionRun calls GET /v1/projects/{ref}/actions/{run_id}: Get the status of an action run.

```go
func (s *BranchesService) GetActionRunLogs(ctx context.Context, ref string, runID string) (string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `runID string`
- **Retornos:** `string`, `*Response`, `error`

GetActionRunLogs calls GET /v1/projects/{ref}/actions/{run_id}/logs: Get the logs of an action run.

```go
func (s *BranchesService) GetBranch(ctx context.Context, ref string, name string) (*BranchResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `name string`
- **Retornos:** `*BranchResponse`, `*Response`, `error`

GetBranch calls GET /v1/projects/{ref}/branches/{name}: Get a database branch.

```go
func (s *BranchesService) GetBranchConfig(ctx context.Context, branchIDOrRef string) (*BranchDetailResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `branchIDOrRef string`
- **Retornos:** `*BranchDetailResponse`, `*Response`, `error`

GetBranchConfig calls GET /v1/branches/{branch_id_or_ref}: Get database branch config.

```go
func (s *BranchesService) ListActionRuns(ctx context.Context, ref string, params *BranchesListActionRunsParams) ([]ActionRun, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *BranchesListActionRunsParams`
- **Retornos:** `[]ActionRun`, `*Response`, `error`

ListActionRuns calls GET /v1/projects/{ref}/actions: List all action runs.

```go
func (s *BranchesService) ListBranches(ctx context.Context, ref string) ([]BranchResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `[]BranchResponse`, `*Response`, `error`

ListBranches calls GET /v1/projects/{ref}/branches: List all database branches.

```go
func (s *BranchesService) MergeBranch(ctx context.Context, branchIDOrRef string, body BranchActionBody) (*BranchUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `branchIDOrRef string`, `body BranchActionBody`
- **Retornos:** `*BranchUpdateResponse`, `*Response`, `error`

MergeBranch calls POST /v1/branches/{branch_id_or_ref}/merge: Merges a database branch.

```go
func (s *BranchesService) PushBranch(ctx context.Context, branchIDOrRef string, body BranchActionBody) (*BranchUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `branchIDOrRef string`, `body BranchActionBody`
- **Retornos:** `*BranchUpdateResponse`, `*Response`, `error`

PushBranch calls POST /v1/branches/{branch_id_or_ref}/push: Pushes a database branch.

```go
func (s *BranchesService) ResetBranch(ctx context.Context, branchIDOrRef string, body BranchActionBody) (*BranchUpdateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `branchIDOrRef string`, `body BranchActionBody`
- **Retornos:** `*BranchUpdateResponse`, `*Response`, `error`

ResetBranch calls POST /v1/branches/{branch_id_or_ref}/reset: Resets a database branch.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *BranchesService) RestoreBranch(ctx context.Context, branchIDOrRef string) (*BranchRestoreResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `branchIDOrRef string`
- **Retornos:** `*BranchRestoreResponse`, `*Response`, `error`

RestoreBranch calls POST /v1/branches/{branch_id_or_ref}/restore: Restore a scheduled branch deletion.

```go
func (s *BranchesService) UpdateActionRunStatus(ctx context.Context, ref string, runID string, body UpdateRunStatusBody) (*UpdateRunStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `runID string`, `body UpdateRunStatusBody`
- **Retornos:** `*UpdateRunStatusResponse`, `*Response`, `error`

UpdateActionRunStatus calls PATCH /v1/projects/{ref}/actions/{run_id}/status: Update the status of an action run.

```go
func (s *BranchesService) UpdateBranchConfig(ctx context.Context, branchIDOrRef string, body UpdateBranchBody) (*BranchResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `branchIDOrRef string`, `body UpdateBranchBody`
- **Retornos:** `*BranchResponse`, `*Response`, `error`

UpdateBranchConfig calls PATCH /v1/branches/{branch_id_or_ref}: Update database branch config.

#### `type BulkUpdateFunctionItem` (struct)

```go
type BulkUpdateFunctionItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt *int64 `json:"created_at,omitempty"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath *string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 *string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap *bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath *string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 *string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT *bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
}
```

BulkUpdateFunctionItem represents the BulkUpdateFunctionBody payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`*int64`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `EntrypointPath` (`*string`) — tag ``json:"entrypoint_path,omitempty"``: EntrypointPath corresponds to the "entrypoint_path" API field.
- `EzbrSHA256` (`*string`) — tag ``json:"ezbr_sha256,omitempty"``: EzbrSHA256 corresponds to the "ezbr_sha256" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `ImportMap` (`*bool`) — tag ``json:"import_map,omitempty"``: ImportMap corresponds to the "import_map" API field.
- `ImportMapPath` (`*string`) — tag ``json:"import_map_path,omitempty"``: ImportMapPath corresponds to the "import_map_path" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Slug` (`string`) — tag ``json:"slug"``: Slug corresponds to the "slug" API field.
- `SourceSHA256` (`*string`) — tag ``json:"source_sha256,omitempty"``: SourceSHA256 corresponds to the "source_sha256" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `VerifyJWT` (`*bool`) — tag ``json:"verify_jwt,omitempty"``: VerifyJWT corresponds to the "verify_jwt" API field.
- `Version` (`int64`) — tag ``json:"version"``: Version corresponds to the "version" API field.

#### `type BulkUpdateFunctionResponse` (struct)

```go
type BulkUpdateFunctionResponse struct {
	// Functions corresponds to the "functions" API field.
	Functions []BulkUpdateFunctionResponseFunctionsItem `json:"functions"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

BulkUpdateFunctionResponse represents the BulkUpdateFunctionResponse_Output payload in the Supabase Management API.

**Campos:**

- `Functions` (`[]BulkUpdateFunctionResponseFunctionsItem`) — tag ``json:"functions"``: Functions corresponds to the "functions" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x BulkUpdateFunctionResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes BulkUpdateFunctionResponse merged with any unknown fields preserved in Extra.

```go
func (x *BulkUpdateFunctionResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes BulkUpdateFunctionResponse while preserving unknown fields in Extra.

#### `type BulkUpdateFunctionResponseFunctionsItem` (struct)

```go
type BulkUpdateFunctionResponseFunctionsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt int64 `json:"created_at"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt int64 `json:"updated_at"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
}
```

BulkUpdateFunctionResponseFunctionsItem represents the BulkUpdateFunctionResponse.functionsItem payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`int64`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `EntrypointPath` (`string`) — tag ``json:"entrypoint_path,omitempty"``: EntrypointPath corresponds to the "entrypoint_path" API field.
- `EzbrSHA256` (`string`) — tag ``json:"ezbr_sha256,omitempty"``: EzbrSHA256 corresponds to the "ezbr_sha256" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `ImportMap` (`bool`) — tag ``json:"import_map,omitempty"``: ImportMap corresponds to the "import_map" API field.
- `ImportMapPath` (`string`) — tag ``json:"import_map_path,omitempty"``: ImportMapPath corresponds to the "import_map_path" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Slug` (`string`) — tag ``json:"slug"``: Slug corresponds to the "slug" API field.
- `SourceSHA256` (`string`) — tag ``json:"source_sha256,omitempty"``: SourceSHA256 corresponds to the "source_sha256" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`int64`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `VerifyJWT` (`bool`) — tag ``json:"verify_jwt,omitempty"``: VerifyJWT corresponds to the "verify_jwt" API field.
- `Version` (`int64`) — tag ``json:"version"``: Version corresponds to the "version" API field.

#### `type ClientCredentialsConfig` (struct)

```go
type ClientCredentialsConfig struct {
	// TokenURL is the OAuth 2.0 token endpoint URL. It must use HTTPS, or HTTP
	// only on loopback addresses, and must not contain userinfo, query, or
	// fragment components.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// Scopes is an optional list of OAuth 2.0 scopes to request.
	Scopes []string
	// AuthInBody sends client_id and client_secret in the form body instead of
	// an HTTP Basic Authorization header when true.
	AuthInBody bool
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

ClientCredentialsConfig configures an OAuth 2.0 client credentials
[TokenSource] created by [ClientCredentials].

**Campos:**

- `TokenURL` (`string`): TokenURL is the OAuth 2.0 token endpoint URL. It must use HTTPS, or HTTP
- `ClientID` (`string`): ClientID is the OAuth 2.0 client identifier.
- `ClientSecret` (`Secret`): ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
- `Scopes` (`[]string`): Scopes is an optional list of OAuth 2.0 scopes to request.
- `AuthInBody` (`bool`): AuthInBody sends client_id and client_secret in the form body instead of
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client used for token requests. It is
- `Timeout` (`time.Duration`): Timeout is the maximum duration for each token endpoint request. Defaults
- `ExpirySkew` (`time.Duration`): ExpirySkew is how early before expiry a cached token is refreshed.
- `MaxResponseBytes` (`int64`): MaxResponseBytes caps the token response body size. Defaults to 1 MiB when
- `Now` (`func() time.Time`): Now returns the current time. Defaults to [time.Now] when nil.

#### `type CommonOption` (struct)

```go
type CommonOption struct {
	// fn mutates cfg when applied.
	fn func(*clientConfig) error
}
```

CommonOption is an option valid for [ManagementClient], [QueuesClient], and
[FunctionsClient]. It implements both [ManagementOption] and [ProjectOption].

**Construtores:**

```go
func WithBaseURL(rawURL string) CommonOption
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `CommonOption`

WithBaseURL overrides the API base URL. Only HTTPS URLs are accepted, except
for loopback addresses (localhost, 127.0.0.0/8, ::1), where HTTP is allowed.
Userinfo, query strings, and fragments are rejected.

```go
func WithHTTPClient(hc *http.Client) CommonOption
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `CommonOption`

WithHTTPClient sets the [*http.Client] used as the base for API requests.
The client copies the struct so the caller's [*http.Client] is never mutated.
The copy keeps Transport and Jar, but its Timeout and CheckRedirect are
replaced: use [WithTimeout] to change the time limit.

```go
func WithHeader(name, value string) CommonOption
```

- **Parâmetros:** `name string`, `value string`
- **Retornos:** `CommonOption`

WithHeader adds a default header sent on every outgoing request. It rejects
invalid header names or values as well as Authorization, apikey, Host, and
Content-Length.

```go
func WithLogger(logger *slog.Logger) CommonOption
```

- **Parâmetros:** `logger *slog.Logger`
- **Retornos:** `CommonOption`

WithLogger configures an [*slog.Logger] that receives Debug-level request
summaries without headers, bodies, SQL statements, or query strings.

```go
func WithMaxResponseBytes(n int64) CommonOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `CommonOption`

WithMaxResponseBytes sets the maximum number of bytes read from an HTTP
response body before returning [ErrResponseTooLarge].

```go
func WithRetry(policy RetryPolicy) CommonOption
```

- **Parâmetros:** `policy RetryPolicy`
- **Retornos:** `CommonOption`

WithRetry configures the [RetryPolicy] used for transient failures on
idempotent read requests.

```go
func WithTimeout(d time.Duration) CommonOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `CommonOption`

WithTimeout sets the per-attempt timeout covering request transmission and
response body reading (or inactivity timeout for streaming operations).

```go
func WithUserAgent(ua string) CommonOption
```

- **Parâmetros:** `ua string`
- **Retornos:** `CommonOption`

WithUserAgent overrides the default User-Agent header ("supabase-sdk-go/<Version>").

#### `type CreateAPIKeyBody` (struct)

```go
type CreateAPIKeyBody struct {
	// Description corresponds to the "description" API field.
	Description *string `json:"description,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// SecretJWTTemplate corresponds to the "secret_jwt_template" API field.
	SecretJWTTemplate map[string]json.RawMessage `json:"secret_jwt_template,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

CreateAPIKeyBody represents the CreateApiKeyBody payload in the Supabase Management API.

**Campos:**

- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description corresponds to the "description" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `SecretJWTTemplate` (`map[string]json.RawMessage`) — tag ``json:"secret_jwt_template,omitempty"``: SecretJWTTemplate corresponds to the "secret_jwt_template" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type CreateBranchBody` (struct)

```go
type CreateBranchBody struct {
	// BranchName corresponds to the "branch_name" API field.
	BranchName string `json:"branch_name"`
	// DesiredInstanceSize corresponds to the "desired_instance_size" API field.
	DesiredInstanceSize *string `json:"desired_instance_size,omitempty"`
	// GitBranch corresponds to the "git_branch" API field.
	GitBranch *string `json:"git_branch,omitempty"`
	// IsDefault corresponds to the "is_default" API field.
	IsDefault *bool `json:"is_default,omitempty"`
	// NotifyURL is hTTP endpoint to receive branch status updates.
	NotifyURL *string `json:"notify_url,omitempty"`
	// Persistent corresponds to the "persistent" API field.
	Persistent *bool `json:"persistent,omitempty"`
	// PostgresEngine is postgres engine version. If not provided, the latest version will be used.
	PostgresEngine *string `json:"postgres_engine,omitempty"`
	// Region corresponds to the "region" API field.
	Region *string `json:"region,omitempty"`
	// ReleaseChannel is release channel. If not provided, GA will be used.
	ReleaseChannel *string `json:"release_channel,omitempty"`
	// Secrets corresponds to the "secrets" API field.
	Secrets map[string]Secret `json:"secrets,omitempty"`
	// WithData corresponds to the "with_data" API field.
	WithData *bool `json:"with_data,omitempty"`
}
```

CreateBranchBody represents the CreateBranchBody payload in the Supabase Management API.

**Campos:**

- `BranchName` (`string`) — tag ``json:"branch_name"``: BranchName corresponds to the "branch_name" API field.
- `DesiredInstanceSize` (`*string`) — tag ``json:"desired_instance_size,omitempty"``: DesiredInstanceSize corresponds to the "desired_instance_size" API field.
- `GitBranch` (`*string`) — tag ``json:"git_branch,omitempty"``: GitBranch corresponds to the "git_branch" API field.
- `IsDefault` (`*bool`) — tag ``json:"is_default,omitempty"``: IsDefault corresponds to the "is_default" API field.
- `NotifyURL` (`*string`) — tag ``json:"notify_url,omitempty"``: NotifyURL is hTTP endpoint to receive branch status updates.
- `Persistent` (`*bool`) — tag ``json:"persistent,omitempty"``: Persistent corresponds to the "persistent" API field.
- `PostgresEngine` (`*string`) — tag ``json:"postgres_engine,omitempty"``: PostgresEngine is postgres engine version. If not provided, the latest version will be used.
- `Region` (`*string`) — tag ``json:"region,omitempty"``: Region corresponds to the "region" API field.
- `ReleaseChannel` (`*string`) — tag ``json:"release_channel,omitempty"``: ReleaseChannel is release channel. If not provided, GA will be used.
- `Secrets` (`map[string]Secret`) — tag ``json:"secrets,omitempty"``: Secrets corresponds to the "secrets" API field.
- `WithData` (`*bool`) — tag ``json:"with_data,omitempty"``: WithData corresponds to the "with_data" API field.

#### `type CreateFunctionBody` (struct)

```go
type CreateFunctionBody struct {
	// Body corresponds to the "body" API field.
	Body string `json:"body"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT *bool `json:"verify_jwt,omitempty"`
}
```

CreateFunctionBody represents the V1CreateFunctionBody payload in the Supabase Management API.

**Campos:**

- `Body` (`string`) — tag ``json:"body"``: Body corresponds to the "body" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Slug` (`string`) — tag ``json:"slug"``: Slug corresponds to the "slug" API field.
- `VerifyJWT` (`*bool`) — tag ``json:"verify_jwt,omitempty"``: VerifyJWT corresponds to the "verify_jwt" API field.

#### `type CreateMigrationBody` (struct)

```go
type CreateMigrationBody struct {
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Query corresponds to the "query" API field.
	Query string `json:"query"`
	// Rollback corresponds to the "rollback" API field.
	Rollback *string `json:"rollback,omitempty"`
}
```

CreateMigrationBody represents the V1CreateMigrationBody payload in the Supabase Management API.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Query` (`string`) — tag ``json:"query"``: Query corresponds to the "query" API field.
- `Rollback` (`*string`) — tag ``json:"rollback,omitempty"``: Rollback corresponds to the "rollback" API field.

#### `type CreateOrganizationV1` (struct)

```go
type CreateOrganizationV1 struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}
```

CreateOrganizationV1 represents the CreateOrganizationV1 payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.

#### `type CreateProjectBody` (struct)

```go
type CreateProjectBody struct {
	// AuthSiteURL is uRL of the authentication site.
	AuthSiteURL *string `json:"auth_site_url,omitempty"`
	// DataAPIExposedSchemas is schemas exposed by the data API.
	DataAPIExposedSchemas []string `json:"data_api_exposed_schemas,omitempty"`
	// DataAPIRevokeDefaultPrivileges is force revoke default privileges for the data API. This flag will be ignored if the organization enforces `true` by default, and cannot be overridden.
	DataAPIRevokeDefaultPrivileges *bool `json:"data_api_revoke_default_privileges,omitempty"`
	// DataAPIUseAPISchema is whether to use the API schema for the data API.
	DataAPIUseAPISchema *bool `json:"data_api_use_api_schema,omitempty"`
	// DBPass is database password.
	DBPass Secret `json:"db_pass"`
	// DBSQL is initial SQL to run on the database. Limited to 1024 characters (1 KiB). For complex database changes, please use migrations https://supabase.com/docs/guides/deployment/database-migrations.
	DBSQL *string `json:"db_sql,omitempty"`
	// DesiredInstanceSize is desired instance size. Omit this field to always default to the smallest possible size.
	DesiredInstanceSize *string `json:"desired_instance_size,omitempty"`
	// GithubInstallationID is gitHub installation ID for linkage. Must first grant access to the repository on the Dashboard.
	GithubInstallationID *int64 `json:"github_installation_id,omitempty"`
	// GithubRepositoryID is gitHub repository ID for linkage. Must first grant access to the repository on the Dashboard.
	GithubRepositoryID *int64 `json:"github_repository_id,omitempty"`
	// HighAvailability is [Experimental] Whether to enable high availability for the project.
	HighAvailability *bool `json:"high_availability,omitempty"`
	// KpsEnabled is this field is deprecated and is ignored in this request.
	KpsEnabled *bool `json:"kps_enabled,omitempty"`
	// Name is name of your project.
	Name string `json:"name"`
	// OrganizationID is deprecated: Use `organization_slug` instead.
	OrganizationID *string `json:"organization_id,omitempty"`
	// OrganizationSlug is organization slug.
	OrganizationSlug string `json:"organization_slug"`
	// Plan is subscription Plan is now set on organization level and is ignored in this request.
	Plan *string `json:"plan,omitempty"`
	// PostgresEngine corresponds to the "postgres_engine" API field.
	PostgresEngine json.RawMessage `json:"postgres_engine,omitempty"`
	// Region is region you want your server to reside in. Use region_selection instead.
	Region *string `json:"region,omitempty"`
	// RegionSelection is region selection. Only one of region or region_selection can be specified.
	RegionSelection *CreateProjectBodyRegionSelection `json:"region_selection,omitempty"`
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel json.RawMessage `json:"release_channel,omitempty"`
	// TemplateURL is template URL used to create the project from the CLI.
	TemplateURL *string `json:"template_url,omitempty"`
}
```

CreateProjectBody represents the V1CreateProjectBody payload in the Supabase Management API.

**Campos:**

- `AuthSiteURL` (`*string`) — tag ``json:"auth_site_url,omitempty"``: AuthSiteURL is uRL of the authentication site.
- `DataAPIExposedSchemas` (`[]string`) — tag ``json:"data_api_exposed_schemas,omitempty"``: DataAPIExposedSchemas is schemas exposed by the data API.
- `DataAPIRevokeDefaultPrivileges` (`*bool`) — tag ``json:"data_api_revoke_default_privileges,omitempty"``: DataAPIRevokeDefaultPrivileges is force revoke default privileges for the data API. This flag will be ignored if the organization enforces `true` by default, and cannot be overridden.
- `DataAPIUseAPISchema` (`*bool`) — tag ``json:"data_api_use_api_schema,omitempty"``: DataAPIUseAPISchema is whether to use the API schema for the data API.
- `DBPass` (`Secret`) — tag ``json:"db_pass"``: DBPass is database password.
- `DBSQL` (`*string`) — tag ``json:"db_sql,omitempty"``: DBSQL is initial SQL to run on the database. Limited to 1024 characters (1 KiB). For complex database changes, please use migrations https://supabase.com/docs/guides/deployment/database-migrations.
- `DesiredInstanceSize` (`*string`) — tag ``json:"desired_instance_size,omitempty"``: DesiredInstanceSize is desired instance size. Omit this field to always default to the smallest possible size.
- `GithubInstallationID` (`*int64`) — tag ``json:"github_installation_id,omitempty"``: GithubInstallationID is gitHub installation ID for linkage. Must first grant access to the repository on the Dashboard.
- `GithubRepositoryID` (`*int64`) — tag ``json:"github_repository_id,omitempty"``: GithubRepositoryID is gitHub repository ID for linkage. Must first grant access to the repository on the Dashboard.
- `HighAvailability` (`*bool`) — tag ``json:"high_availability,omitempty"``: HighAvailability is [Experimental] Whether to enable high availability for the project.
- `KpsEnabled` (`*bool`) — tag ``json:"kps_enabled,omitempty"``: KpsEnabled is this field is deprecated and is ignored in this request.
- `Name` (`string`) — tag ``json:"name"``: Name is name of your project.
- `OrganizationID` (`*string`) — tag ``json:"organization_id,omitempty"``: OrganizationID is deprecated: Use `organization_slug` instead.
- `OrganizationSlug` (`string`) — tag ``json:"organization_slug"``: OrganizationSlug is organization slug.
- `Plan` (`*string`) — tag ``json:"plan,omitempty"``: Plan is subscription Plan is now set on organization level and is ignored in this request.
- `PostgresEngine` (`json.RawMessage`) — tag ``json:"postgres_engine,omitempty"``: PostgresEngine corresponds to the "postgres_engine" API field.
- `Region` (`*string`) — tag ``json:"region,omitempty"``: Region is region you want your server to reside in. Use region_selection instead.
- `RegionSelection` (`*CreateProjectBodyRegionSelection`) — tag ``json:"region_selection,omitempty"``: RegionSelection is region selection. Only one of region or region_selection can be specified.
- `ReleaseChannel` (`json.RawMessage`) — tag ``json:"release_channel,omitempty"``: ReleaseChannel corresponds to the "release_channel" API field.
- `TemplateURL` (`*string`) — tag ``json:"template_url,omitempty"``: TemplateURL is template URL used to create the project from the CLI.

#### `type CreateProjectBodyRegionSelection` (struct)

```go
type CreateProjectBodyRegionSelection struct {
	// Code is the Smart Region Group's code. The codes supported are not a stable API, and should be retrieved from the /available-regions endpoint.
	Code *string `json:"code,omitempty"`
	// Type corresponds to the "type" API field.
	Type *string `json:"type,omitempty"`
}
```

CreateProjectBodyRegionSelection represents the CreateProjectBody.region_selection payload in the Supabase Management API.

**Campos:**

- `Code` (`*string`) — tag ``json:"code,omitempty"``: Code is the Smart Region Group's code. The codes supported are not a stable API, and should be retrieved from the /available-regions endpoint.
- `Type` (`*string`) — tag ``json:"type,omitempty"``: Type corresponds to the "type" API field.

#### `type CreateProjectClaimTokenResponse` (struct)

```go
type CreateProjectClaimTokenResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// CreatedBy corresponds to the "created_by" API field.
	CreatedBy string `json:"created_by"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt string `json:"expires_at"`
	// Token corresponds to the "token" API field.
	Token Secret `json:"token"`
	// TokenAlias corresponds to the "token_alias" API field.
	TokenAlias string `json:"token_alias"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CreateProjectClaimTokenResponse represents the CreateProjectClaimTokenResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `CreatedBy` (`string`) — tag ``json:"created_by"``: CreatedBy corresponds to the "created_by" API field.
- `ExpiresAt` (`string`) — tag ``json:"expires_at"``: ExpiresAt corresponds to the "expires_at" API field.
- `Token` (`Secret`) — tag ``json:"token"``: Token corresponds to the "token" API field.
- `TokenAlias` (`string`) — tag ``json:"token_alias"``: TokenAlias corresponds to the "token_alias" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x CreateProjectClaimTokenResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CreateProjectClaimTokenResponse merged with any unknown fields preserved in Extra.

```go
func (x *CreateProjectClaimTokenResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CreateProjectClaimTokenResponse while preserving unknown fields in Extra.

#### `type CreateProviderBody` (struct)

```go
type CreateProviderBody struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *CreateProviderBodyAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope is when `true`, the provider's SAML ACS URL and entity ID are scoped to its own provider ID instead of the ones shared by all SAML providers in the project. The same signing key is still used. This cannot be changed once the provider is created.
	DedicatedScope *bool `json:"dedicated_scope,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []string `json:"domains,omitempty"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL *string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML *string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat *string `json:"name_id_format,omitempty"`
	// Type is what type of provider will be created.
	Type string `json:"type"`
}
```

CreateProviderBody represents the CreateProviderBody payload in the Supabase Management API.

**Campos:**

- `AttributeMapping` (`*CreateProviderBodyAttributeMapping`) — tag ``json:"attribute_mapping,omitempty"``: AttributeMapping corresponds to the "attribute_mapping" API field.
- `DedicatedScope` (`*bool`) — tag ``json:"dedicated_scope,omitempty"``: DedicatedScope is when `true`, the provider's SAML ACS URL and entity ID are scoped to its own provider ID instead of the ones shared by all SAML providers in the project. The same signing key is still used. This cannot be changed once the provider is created.
- `Domains` (`[]string`) — tag ``json:"domains,omitempty"``: Domains corresponds to the "domains" API field.
- `MetadataURL` (`*string`) — tag ``json:"metadata_url,omitempty"``: MetadataURL corresponds to the "metadata_url" API field.
- `MetadataXML` (`*string`) — tag ``json:"metadata_xml,omitempty"``: MetadataXML corresponds to the "metadata_xml" API field.
- `NameIDFormat` (`*string`) — tag ``json:"name_id_format,omitempty"``: NameIDFormat corresponds to the "name_id_format" API field.
- `Type` (`string`) — tag ``json:"type"``: Type is what type of provider will be created.

#### `type CreateProviderBodyAttributeMapping` (struct)

```go
type CreateProviderBodyAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]CreateProviderBodyAttributeMappingKeysValue `json:"keys"`
}
```

CreateProviderBodyAttributeMapping represents the CreateProviderBody.attribute_mapping payload in the Supabase Management API.

**Campos:**

- `Keys` (`map[string]CreateProviderBodyAttributeMappingKeysValue`) — tag ``json:"keys"``: Keys corresponds to the "keys" API field.

#### `type CreateProviderBodyAttributeMappingKeysValue` (struct)

```go
type CreateProviderBodyAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array *bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}
```

CreateProviderBodyAttributeMappingKeysValue represents the CreateProviderBodyAttributeMapping.keysValue payload in the Supabase Management API.

**Campos:**

- `Array` (`*bool`) — tag ``json:"array,omitempty"``: Array corresponds to the "array" API field.
- `Default` (`json.RawMessage`) — tag ``json:"default,omitempty"``: Default corresponds to the "default" API field.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Names` (`[]string`) — tag ``json:"names,omitempty"``: Names corresponds to the "names" API field.

#### `type CreateProviderResponse` (struct)

```go
type CreateProviderResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []CreateProviderResponseDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *CreateProviderResponseSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CreateProviderResponse represents the CreateProviderResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domains` (`[]CreateProviderResponseDomainsItem`) — tag ``json:"domains,omitempty"``: Domains corresponds to the "domains" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `SAML` (`*CreateProviderResponseSAML`) — tag ``json:"saml,omitempty"``: SAML corresponds to the "saml" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x CreateProviderResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CreateProviderResponse merged with any unknown fields preserved in Extra.

```go
func (x *CreateProviderResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CreateProviderResponse while preserving unknown fields in Extra.

#### `type CreateProviderResponseDomainsItem` (struct)

```go
type CreateProviderResponseDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}
```

CreateProviderResponseDomainsItem represents the CreateProviderResponse.domainsItem payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domain` (`string`) — tag ``json:"domain,omitempty"``: Domain corresponds to the "domain" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.

#### `type CreateProviderResponseSAML` (struct)

```go
type CreateProviderResponseSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *CreateProviderResponseSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope corresponds to the "dedicated_scope" API field.
	DedicatedScope bool `json:"dedicated_scope,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}
```

CreateProviderResponseSAML represents the CreateProviderResponse.saml payload in the Supabase Management API.

**Campos:**

- `AttributeMapping` (`*CreateProviderResponseSAMLAttributeMapping`) — tag ``json:"attribute_mapping,omitempty"``: AttributeMapping corresponds to the "attribute_mapping" API field.
- `DedicatedScope` (`bool`) — tag ``json:"dedicated_scope,omitempty"``: DedicatedScope corresponds to the "dedicated_scope" API field.
- `EntityID` (`string`) — tag ``json:"entity_id"``: EntityID corresponds to the "entity_id" API field.
- `MetadataURL` (`string`) — tag ``json:"metadata_url,omitempty"``: MetadataURL corresponds to the "metadata_url" API field.
- `MetadataXML` (`string`) — tag ``json:"metadata_xml,omitempty"``: MetadataXML corresponds to the "metadata_xml" API field.
- `NameIDFormat` (`string`) — tag ``json:"name_id_format,omitempty"``: NameIDFormat corresponds to the "name_id_format" API field.

#### `type CreateProviderResponseSAMLAttributeMapping` (struct)

```go
type CreateProviderResponseSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]CreateProviderResponseSAMLAttributeMappingKeysValue `json:"keys"`
}
```

CreateProviderResponseSAMLAttributeMapping represents the CreateProviderResponseSAML.attribute_mapping payload in the Supabase Management API.

**Campos:**

- `Keys` (`map[string]CreateProviderResponseSAMLAttributeMappingKeysValue`) — tag ``json:"keys"``: Keys corresponds to the "keys" API field.

#### `type CreateProviderResponseSAMLAttributeMappingKeysValue` (struct)

```go
type CreateProviderResponseSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}
```

CreateProviderResponseSAMLAttributeMappingKeysValue represents the CreateProviderResponseSAMLAttributeMapping.keysValue payload in the Supabase Management API.

**Campos:**

- `Array` (`bool`) — tag ``json:"array,omitempty"``: Array corresponds to the "array" API field.
- `Default` (`json.RawMessage`) — tag ``json:"default,omitempty"``: Default corresponds to the "default" API field.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Names` (`[]string`) — tag ``json:"names,omitempty"``: Names corresponds to the "names" API field.

#### `type CreateRoleBody` (struct)

```go
type CreateRoleBody struct {
	// ReadOnly corresponds to the "read_only" API field.
	ReadOnly bool `json:"read_only"`
}
```

CreateRoleBody represents the CreateRoleBody payload in the Supabase Management API.

**Campos:**

- `ReadOnly` (`bool`) — tag ``json:"read_only"``: ReadOnly corresponds to the "read_only" API field.

#### `type CreateRoleResponse` (struct)

```go
type CreateRoleResponse struct {
	// Password corresponds to the "password" API field.
	Password Secret `json:"password"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
	// TTLSeconds corresponds to the "ttl_seconds" API field.
	TTLSeconds int64 `json:"ttl_seconds"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

CreateRoleResponse represents the CreateRoleResponse_Output payload in the Supabase Management API.

**Campos:**

- `Password` (`Secret`) — tag ``json:"password"``: Password corresponds to the "password" API field.
- `Role` (`string`) — tag ``json:"role"``: Role corresponds to the "role" API field.
- `TTLSeconds` (`int64`) — tag ``json:"ttl_seconds"``: TTLSeconds corresponds to the "ttl_seconds" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x CreateRoleResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes CreateRoleResponse merged with any unknown fields preserved in Extra.

```go
func (x *CreateRoleResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes CreateRoleResponse while preserving unknown fields in Extra.

#### `type CreateSigningKeyBody` (struct)

```go
type CreateSigningKeyBody struct {
	// Algorithm corresponds to the "algorithm" API field.
	Algorithm string `json:"algorithm"`
	// PrivateJWK corresponds to the "private_jwk" API field.
	PrivateJWK *CreateSigningKeyBodyPrivateJWK `json:"private_jwk,omitempty"`
	// Status corresponds to the "status" API field.
	Status *string `json:"status,omitempty"`
}
```

CreateSigningKeyBody represents the CreateSigningKeyBody payload in the Supabase Management API.

**Campos:**

- `Algorithm` (`string`) — tag ``json:"algorithm"``: Algorithm corresponds to the "algorithm" API field.
- `PrivateJWK` (`*CreateSigningKeyBodyPrivateJWK`) — tag ``json:"private_jwk,omitempty"``: PrivateJWK corresponds to the "private_jwk" API field.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status corresponds to the "status" API field.

#### `type CreateSigningKeyBodyPrivateJWK` (struct)

```go
type CreateSigningKeyBodyPrivateJWK struct {
	// Alg corresponds to the "alg" API field.
	Alg *string `json:"alg,omitempty"`
	// D corresponds to the "d" API field.
	D *string `json:"d,omitempty"`
	// Dp corresponds to the "dp" API field.
	Dp *string `json:"dp,omitempty"`
	// Dq corresponds to the "dq" API field.
	Dq *string `json:"dq,omitempty"`
	// E corresponds to the "e" API field.
	E *string `json:"e,omitempty"`
	// Ext corresponds to the "ext" API field.
	Ext *bool `json:"ext,omitempty"`
	// KeyOps corresponds to the "key_ops" API field.
	KeyOps []string `json:"key_ops,omitempty"`
	// Kid corresponds to the "kid" API field.
	Kid *string `json:"kid,omitempty"`
	// Kty corresponds to the "kty" API field.
	Kty *string `json:"kty,omitempty"`
	// N corresponds to the "n" API field.
	N *string `json:"n,omitempty"`
	// P corresponds to the "p" API field.
	P *string `json:"p,omitempty"`
	// Q corresponds to the "q" API field.
	Q *string `json:"q,omitempty"`
	// Qi corresponds to the "qi" API field.
	Qi *string `json:"qi,omitempty"`
	// Use corresponds to the "use" API field.
	Use *string `json:"use,omitempty"`
	// Crv corresponds to the "crv" API field.
	Crv *string `json:"crv,omitempty"`
	// X corresponds to the "x" API field.
	X *string `json:"x,omitempty"`
	// Y corresponds to the "y" API field.
	Y *string `json:"y,omitempty"`
	// K corresponds to the "k" API field.
	K *string `json:"k,omitempty"`
}
```

CreateSigningKeyBodyPrivateJWK represents the CreateSigningKeyBody.private_jwk payload in the Supabase Management API.

**Campos:**

- `Alg` (`*string`) — tag ``json:"alg,omitempty"``: Alg corresponds to the "alg" API field.
- `D` (`*string`) — tag ``json:"d,omitempty"``: D corresponds to the "d" API field.
- `Dp` (`*string`) — tag ``json:"dp,omitempty"``: Dp corresponds to the "dp" API field.
- `Dq` (`*string`) — tag ``json:"dq,omitempty"``: Dq corresponds to the "dq" API field.
- `E` (`*string`) — tag ``json:"e,omitempty"``: E corresponds to the "e" API field.
- `Ext` (`*bool`) — tag ``json:"ext,omitempty"``: Ext corresponds to the "ext" API field.
- `KeyOps` (`[]string`) — tag ``json:"key_ops,omitempty"``: KeyOps corresponds to the "key_ops" API field.
- `Kid` (`*string`) — tag ``json:"kid,omitempty"``: Kid corresponds to the "kid" API field.
- `Kty` (`*string`) — tag ``json:"kty,omitempty"``: Kty corresponds to the "kty" API field.
- `N` (`*string`) — tag ``json:"n,omitempty"``: N corresponds to the "n" API field.
- `P` (`*string`) — tag ``json:"p,omitempty"``: P corresponds to the "p" API field.
- `Q` (`*string`) — tag ``json:"q,omitempty"``: Q corresponds to the "q" API field.
- `Qi` (`*string`) — tag ``json:"qi,omitempty"``: Qi corresponds to the "qi" API field.
- `Use` (`*string`) — tag ``json:"use,omitempty"``: Use corresponds to the "use" API field.
- `Crv` (`*string`) — tag ``json:"crv,omitempty"``: Crv corresponds to the "crv" API field.
- `X` (`*string`) — tag ``json:"x,omitempty"``: X corresponds to the "x" API field.
- `Y` (`*string`) — tag ``json:"y,omitempty"``: Y corresponds to the "y" API field.
- `K` (`*string`) — tag ``json:"k,omitempty"``: K corresponds to the "k" API field.

#### `type CreateThirdPartyAuthBody` (struct)

```go
type CreateThirdPartyAuthBody struct {
	// CustomJWKS is deprecated: has no effect. Signing keys are only resolved from `jwks_url` or `oidc_issuer_url`.
	CustomJWKS json.RawMessage `json:"custom_jwks,omitempty"`
	// JWKSURL corresponds to the "jwks_url" API field.
	JWKSURL *string `json:"jwks_url,omitempty"`
	// OIDCIssuerURL corresponds to the "oidc_issuer_url" API field.
	OIDCIssuerURL *string `json:"oidc_issuer_url,omitempty"`
}
```

CreateThirdPartyAuthBody represents the CreateThirdPartyAuthBody payload in the Supabase Management API.

**Campos:**

- `CustomJWKS` (`json.RawMessage`) — tag ``json:"custom_jwks,omitempty"``: CustomJWKS is deprecated: has no effect. Signing keys are only resolved from `jwks_url` or `oidc_issuer_url`.
- `JWKSURL` (`*string`) — tag ``json:"jwks_url,omitempty"``: JWKSURL corresponds to the "jwks_url" API field.
- `OIDCIssuerURL` (`*string`) — tag ``json:"oidc_issuer_url,omitempty"``: OIDCIssuerURL corresponds to the "oidc_issuer_url" API field.

#### `type DatabaseGenerateTypescriptTypesParams` (struct)

```go
type DatabaseGenerateTypescriptTypesParams struct {
	// IncludedSchemas sets the "included_schemas" query parameter.
	IncludedSchemas string
}
```

DatabaseGenerateTypescriptTypesParams holds query parameters for [DatabaseService.GenerateTypescriptTypes].

**Campos:**

- `IncludedSchemas` (`string`): IncludedSchemas sets the "included_schemas" query parameter.

#### `type DatabaseGetDatabaseOpenapiParams` (struct)

```go
type DatabaseGetDatabaseOpenapiParams struct {
	// Schema sets the "schema" query parameter: The database schema to generate the OpenAPI spec for.
	Schema string
}
```

DatabaseGetDatabaseOpenapiParams holds query parameters for [DatabaseService.GetDatabaseOpenapi].

**Campos:**

- `Schema` (`string`): Schema sets the "schema" query parameter: The database schema to generate the OpenAPI spec for.

#### `type DatabaseGetRestorePointParams` (struct)

```go
type DatabaseGetRestorePointParams struct {
	// Name sets the "name" query parameter.
	Name string
}
```

DatabaseGetRestorePointParams holds query parameters for [DatabaseService.GetRestorePoint].

**Campos:**

- `Name` (`string`): Name sets the "name" query parameter.

#### `type DatabaseListSnippetsParams` (struct)

```go
type DatabaseListSnippetsParams struct {
	// ProjectRef sets the "project_ref" query parameter: Project ref.
	ProjectRef string
	// Cursor sets the "cursor" query parameter.
	Cursor string
	// Limit sets the "limit" query parameter.
	Limit string
	// SortBy sets the "sort_by" query parameter.
	SortBy string
	// SortOrder sets the "sort_order" query parameter.
	SortOrder string
}
```

DatabaseListSnippetsParams holds query parameters for [DatabaseService.ListSnippets].

**Campos:**

- `ProjectRef` (`string`): ProjectRef sets the "project_ref" query parameter: Project ref.
- `Cursor` (`string`): Cursor sets the "cursor" query parameter.
- `Limit` (`string`): Limit sets the "limit" query parameter.
- `SortBy` (`string`): SortBy sets the "sort_by" query parameter.
- `SortOrder` (`string`): SortOrder sets the "sort_order" query parameter.

#### `type DatabaseRollbackMigrationsParams` (struct)

```go
type DatabaseRollbackMigrationsParams struct {
	// Gte sets the "gte" query parameter: Rollback migrations greater or equal to this version.
	Gte string
}
```

DatabaseRollbackMigrationsParams holds query parameters for [DatabaseService.RollbackMigrations].

**Campos:**

- `Gte` (`string`): Gte sets the "gte" query parameter: Rollback migrations greater or equal to this version.

#### `type DatabaseService` (struct)

```go
type DatabaseService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

DatabaseService provides Database operations on the Supabase Management API.

**Métodos:**

```go
func (s *DatabaseService) AcceptInviteExternalJITAccess(ctx context.Context, ref string, body AcceptInviteExternalUserJITAccessBody) (*JITAccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body AcceptInviteExternalUserJITAccessBody`
- **Retornos:** `*JITAccessResponse`, `*Response`, `error`

AcceptInviteExternalJITAccess calls POST /v1/projects/{ref}/database/jit/invite/accept: Accepts invitation for JIT database access.

```go
func (s *DatabaseService) ApplyMigration(ctx context.Context, ref string, body CreateMigrationBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body CreateMigrationBody`
- **Retornos:** `*Response`, `error`

ApplyMigration calls POST /v1/projects/{ref}/database/migrations: Apply a database migration.

```go
func (s *DatabaseService) AuthorizeJITAccess(ctx context.Context, ref string, body AuthorizeJITAccessBody) (*JITAuthorizeAccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body AuthorizeJITAccessBody`
- **Retornos:** `*JITAuthorizeAccessResponse`, `*Response`, `error`

AuthorizeJITAccess calls POST /v1/projects/{ref}/database/jit: Authorize user-id to role mappings for JIT access.

```go
func (s *DatabaseService) CreateLoginRole(ctx context.Context, ref string, body CreateRoleBody) (*CreateRoleResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body CreateRoleBody`
- **Retornos:** `*CreateRoleResponse`, `*Response`, `error`

CreateLoginRole calls POST /v1/projects/{ref}/cli/login-role: Create a login role for CLI with temporary password.

```go
func (s *DatabaseService) CreateRestorePoint(ctx context.Context, ref string, body RestorePointPostBody) (*RestorePointResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body RestorePointPostBody`
- **Retornos:** `*RestorePointResponse`, `*Response`, `error`

CreateRestorePoint calls POST /v1/projects/{ref}/database/backups/restore-point: Initiates a creation of a restore point for a database.

```go
func (s *DatabaseService) DeleteInviteExternalJITAccess(ctx context.Context, ref string, inviteID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `inviteID string`
- **Retornos:** `*Response`, `error`

DeleteInviteExternalJITAccess calls DELETE /v1/projects/{ref}/database/jit/invite/{invite_id}: Deletes the invite for an external user to a database for JIT access.

```go
func (s *DatabaseService) DeleteJITAccess(ctx context.Context, ref string, userID string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `userID string`
- **Retornos:** `*Response`, `error`

DeleteJITAccess calls DELETE /v1/projects/{ref}/database/jit/{user_id}: Delete JIT access by user-id.

```go
func (s *DatabaseService) DeleteLoginRoles(ctx context.Context, ref string) (*DeleteRolesResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*DeleteRolesResponse`, `*Response`, `error`

DeleteLoginRoles calls DELETE /v1/projects/{ref}/cli/login-role: Delete existing login roles used by CLI.

```go
func (s *DatabaseService) DisableReadonlyModeTemporarily(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

DisableReadonlyModeTemporarily calls POST /v1/projects/{ref}/readonly/temporary-disable: Disables project's readonly mode for the next 15 minutes.

```go
func (s *DatabaseService) EnableDatabaseWebhook(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

EnableDatabaseWebhook calls POST /v1/projects/{ref}/database/webhooks/enable: Enables Database Webhooks on the project.

```go
func (s *DatabaseService) GenerateTypescriptTypes(ctx context.Context, ref string, params *DatabaseGenerateTypescriptTypesParams) (*TypescriptResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *DatabaseGenerateTypescriptTypesParams`
- **Retornos:** `*TypescriptResponse`, `*Response`, `error`

GenerateTypescriptTypes calls GET /v1/projects/{ref}/types/typescript: Generate TypeScript types.

```go
func (s *DatabaseService) GetBackupSchedule(ctx context.Context, ref string) (*BackupScheduleResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*BackupScheduleResponse`, `*Response`, `error`

GetBackupSchedule calls GET /v1/projects/{ref}/database/backups/schedule: Gets the backup schedule for a project.

```go
func (s *DatabaseService) GetDatabaseMetadata(ctx context.Context, ref string) (*GetProjectDBMetadataResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*GetProjectDBMetadataResponse`, `*Response`, `error`

GetDatabaseMetadata calls GET /v1/projects/{ref}/database/context: Gets database metadata for the given project..

```go
func (s *DatabaseService) GetDatabaseOpenapi(ctx context.Context, ref string, params *DatabaseGetDatabaseOpenapiParams) (json.RawMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *DatabaseGetDatabaseOpenapiParams`
- **Retornos:** `json.RawMessage`, `*Response`, `error`

GetDatabaseOpenapi calls GET /v1/projects/{ref}/database/openapi: Get PostgREST OpenAPI spec.

```go
func (s *DatabaseService) GetJITAccess(ctx context.Context, ref string) (*JITAccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*JITAccessResponse`, `*Response`, `error`

GetJITAccess calls GET /v1/projects/{ref}/database/jit: Get user-id to role mappings for JIT access.

```go
func (s *DatabaseService) GetJITAccessConfig(ctx context.Context, ref string) (*JitAccessConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*JitAccessConfigResponse`, `*Response`, `error`

GetJITAccessConfig calls GET /v1/projects/{ref}/jit-access: Get project's temporary access configuration.

```go
func (s *DatabaseService) GetMigration(ctx context.Context, ref string, version string) (*GetMigrationResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `version string`
- **Retornos:** `*GetMigrationResponse`, `*Response`, `error`

GetMigration calls GET /v1/projects/{ref}/database/migrations/{version}: Fetch an existing entry from migration history.

```go
func (s *DatabaseService) GetPoolerConfig(ctx context.Context, ref string) ([]SupavisorConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `[]SupavisorConfigResponse`, `*Response`, `error`

GetPoolerConfig calls GET /v1/projects/{ref}/config/database/pooler: Gets project's supavisor config.

```go
func (s *DatabaseService) GetPostgresConfig(ctx context.Context, ref string) (*PostgresConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*PostgresConfigResponse`, `*Response`, `error`

GetPostgresConfig calls GET /v1/projects/{ref}/config/database/postgres: Gets project's Postgres config.

```go
func (s *DatabaseService) GetProjectPgbouncerConfig(ctx context.Context, ref string) (*PgbouncerConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*PgbouncerConfigResponse`, `*Response`, `error`

GetProjectPgbouncerConfig calls GET /v1/projects/{ref}/config/database/pgbouncer: Get project's pgbouncer config.

```go
func (s *DatabaseService) GetReadonlyModeStatus(ctx context.Context, ref string) (*ReadOnlyStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*ReadOnlyStatusResponse`, `*Response`, `error`

GetReadonlyModeStatus calls GET /v1/projects/{ref}/readonly: Returns project's readonly mode status.

```go
func (s *DatabaseService) GetRestorePoint(ctx context.Context, ref string, params *DatabaseGetRestorePointParams) (*RestorePointResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *DatabaseGetRestorePointParams`
- **Retornos:** `*RestorePointResponse`, `*Response`, `error`

GetRestorePoint calls GET /v1/projects/{ref}/database/backups/restore-point: Get restore points for project.

```go
func (s *DatabaseService) GetSSLEnforcementConfig(ctx context.Context, ref string) (*SSLEnforcementResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*SSLEnforcementResponse`, `*Response`, `error`

GetSSLEnforcementConfig calls GET /v1/projects/{ref}/ssl-enforcement: Get project's SSL enforcement configuration..

```go
func (s *DatabaseService) GetSnippet(ctx context.Context, iD string) (*SnippetResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `iD string`
- **Retornos:** `*SnippetResponse`, `*Response`, `error`

GetSnippet calls GET /v1/snippets/{id}: Gets a specific SQL snippet.

```go
func (s *DatabaseService) InviteExternalJITAccess(ctx context.Context, ref string, body InviteExternalUserJITAccessBody) (*InviteExternalUserJITResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body InviteExternalUserJITAccessBody`
- **Retornos:** `*InviteExternalUserJITResponse`, `*Response`, `error`

InviteExternalJITAccess calls POST /v1/projects/{ref}/database/jit/invite: Invites an external user to a database for JIT access.

```go
func (s *DatabaseService) ListBackups(ctx context.Context, ref string) (*BackupsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*BackupsResponse`, `*Response`, `error`

ListBackups calls GET /v1/projects/{ref}/database/backups: Lists all backups.

```go
func (s *DatabaseService) ListJITAccess(ctx context.Context, ref string) (*JITListAccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*JITListAccessResponse`, `*Response`, `error`

ListJITAccess calls GET /v1/projects/{ref}/database/jit/list: List all user-id to role mappings for JIT access.

```go
func (s *DatabaseService) ListMigrationHistory(ctx context.Context, ref string) ([]Migration, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `[]Migration`, `*Response`, `error`

ListMigrationHistory calls GET /v1/projects/{ref}/database/migrations: List applied migration versions.

```go
func (s *DatabaseService) ListSnippets(ctx context.Context, params *DatabaseListSnippetsParams) (*SnippetList, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params *DatabaseListSnippetsParams`
- **Retornos:** `*SnippetList`, `*Response`, `error`

ListSnippets calls GET /v1/snippets: Lists SQL snippets for the logged in user.

```go
func (s *DatabaseService) PatchMigration(ctx context.Context, ref string, version string, body PatchMigrationBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `version string`, `body PatchMigrationBody`
- **Retornos:** `*Response`, `error`

PatchMigration calls PATCH /v1/projects/{ref}/database/migrations/{version}: Patch an existing entry in migration history.

```go
func (s *DatabaseService) PatchPostgresConfig(ctx context.Context, ref string, body UpdatePostgresConfigBody) (*PostgresConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdatePostgresConfigBody`
- **Retornos:** `*PostgresConfigResponse`, `*Response`, `error`

PatchPostgresConfig calls PATCH /v1/projects/{ref}/config/database/postgres: Partially updates project's Postgres config.

```go
func (s *DatabaseService) Query(ctx context.Context, ref string, body RunQueryBody) (json.RawMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body RunQueryBody`
- **Retornos:** `json.RawMessage`, `*Response`, `error`

Query calls POST /v1/projects/{ref}/database/query: Run sql query.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

The caller's SQL query and parameter values (>= 3 characters) are never
included in logs or error messages, and are redacted if echoed back by the
server. Prefer passing dynamic values in body.Parameters instead of
interpolating them into body.Query.

```go
func (s *DatabaseService) QueryReadOnly(ctx context.Context, ref string, body ReadOnlyQueryBody) (json.RawMessage, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body ReadOnlyQueryBody`
- **Retornos:** `json.RawMessage`, `*Response`, `error`

QueryReadOnly calls POST /v1/projects/{ref}/database/query/read-only: Run a sql query as supabase_read_only_user.

The caller's SQL query and parameter values (>= 3 characters) are never
included in logs or error messages, and are redacted if echoed back by the
server. Prefer passing dynamic values in body.Parameters instead of
interpolating them into body.Query.

```go
func (s *DatabaseService) RemoveReadReplica(ctx context.Context, ref string, body RemoveReadReplicaBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body RemoveReadReplicaBody`
- **Retornos:** `*Response`, `error`

RemoveReadReplica calls POST /v1/projects/{ref}/read-replicas/remove: Remove a read replica.

```go
func (s *DatabaseService) RestoreBackup(ctx context.Context, ref string, body RestoreBackupBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body RestoreBackupBody`
- **Retornos:** `*Response`, `error`

RestoreBackup calls POST /v1/projects/{ref}/database/backups/restore: Restores a physical backup for a database.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *DatabaseService) RestorePITR(ctx context.Context, ref string, body RestorePITRBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body RestorePITRBody`
- **Retornos:** `*Response`, `error`

RestorePITR calls POST /v1/projects/{ref}/database/backups/restore-pitr: Restores a PITR backup for a database.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *DatabaseService) RollbackMigrations(ctx context.Context, ref string, params *DatabaseRollbackMigrationsParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *DatabaseRollbackMigrationsParams`
- **Retornos:** `*Response`, `error`

RollbackMigrations calls DELETE /v1/projects/{ref}/database/migrations: Rollback database migrations and remove them from history table.

```go
func (s *DatabaseService) SetupReadReplica(ctx context.Context, ref string, body SetUpReadReplicaBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body SetUpReadReplicaBody`
- **Retornos:** `*Response`, `error`

SetupReadReplica calls POST /v1/projects/{ref}/read-replicas/setup: Set up a read replica.

```go
func (s *DatabaseService) Undo(ctx context.Context, ref string, body UndoBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UndoBody`
- **Retornos:** `*Response`, `error`

Undo calls POST /v1/projects/{ref}/database/backups/undo: Initiates an undo to a given restore point.

```go
func (s *DatabaseService) UpdateBackupSchedule(ctx context.Context, ref string, body UpdateBackupScheduleBody) (*BackupScheduleResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdateBackupScheduleBody`
- **Retornos:** `*BackupScheduleResponse`, `*Response`, `error`

UpdateBackupSchedule calls PATCH /v1/projects/{ref}/database/backups/schedule: Updates the backup schedule time for a project.

```go
func (s *DatabaseService) UpdateDatabasePassword(ctx context.Context, ref string, body UpdatePasswordBody) (*UpdatePasswordResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdatePasswordBody`
- **Retornos:** `*UpdatePasswordResponse`, `*Response`, `error`

UpdateDatabasePassword calls PATCH /v1/projects/{ref}/database/password: Updates the database password.

```go
func (s *DatabaseService) UpdateJITAccess(ctx context.Context, ref string, body UpdateJITAccessBody) (*JITAccessResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdateJITAccessBody`
- **Retornos:** `*JITAccessResponse`, `*Response`, `error`

UpdateJITAccess calls PUT /v1/projects/{ref}/database/jit: Updates a user mapping for JIT access.

```go
func (s *DatabaseService) UpdateJITAccessConfig(ctx context.Context, ref string, body JITAccessRequestRequest) (*JitAccessConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body JITAccessRequestRequest`
- **Retornos:** `*JitAccessConfigResponse`, `*Response`, `error`

UpdateJITAccessConfig calls PUT /v1/projects/{ref}/jit-access: Update project's temporary access configuration.

```go
func (s *DatabaseService) UpdatePoolerConfig(ctx context.Context, ref string, body UpdateSupavisorConfigBody) (*UpdateSupavisorConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdateSupavisorConfigBody`
- **Retornos:** `*UpdateSupavisorConfigResponse`, `*Response`, `error`

UpdatePoolerConfig calls PATCH /v1/projects/{ref}/config/database/pooler: Updates project's supavisor config.

```go
func (s *DatabaseService) UpdatePostgresConfig(ctx context.Context, ref string, body UpdatePostgresConfigBody) (*PostgresConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdatePostgresConfigBody`
- **Retornos:** `*PostgresConfigResponse`, `*Response`, `error`

UpdatePostgresConfig calls PUT /v1/projects/{ref}/config/database/postgres: Updates project's Postgres config.

```go
func (s *DatabaseService) UpdateSSLEnforcementConfig(ctx context.Context, ref string, body SSLEnforcementRequest) (*SSLEnforcementResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body SSLEnforcementRequest`
- **Retornos:** `*SSLEnforcementResponse`, `*Response`, `error`

UpdateSSLEnforcementConfig calls PUT /v1/projects/{ref}/ssl-enforcement: Update project's SSL enforcement configuration..

```go
func (s *DatabaseService) UpsertMigration(ctx context.Context, ref string, body UpsertMigrationBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpsertMigrationBody`
- **Retornos:** `*Response`, `error`

UpsertMigration calls PUT /v1/projects/{ref}/database/migrations: Upsert a database migration without applying.

#### `type DatabaseUpgradeStatusResponse` (struct)

```go
type DatabaseUpgradeStatusResponse struct {
	// DatabaseUpgradeStatus corresponds to the "databaseUpgradeStatus" API field.
	DatabaseUpgradeStatus *DatabaseUpgradeStatusResponseDatabaseUpgradeStatus `json:"databaseUpgradeStatus,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DatabaseUpgradeStatusResponse represents the DatabaseUpgradeStatusResponse_Output payload in the Supabase Management API.

**Campos:**

- `DatabaseUpgradeStatus` (`*DatabaseUpgradeStatusResponseDatabaseUpgradeStatus`) — tag ``json:"databaseUpgradeStatus,omitempty"``: DatabaseUpgradeStatus corresponds to the "databaseUpgradeStatus" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x DatabaseUpgradeStatusResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes DatabaseUpgradeStatusResponse merged with any unknown fields preserved in Extra.

```go
func (x *DatabaseUpgradeStatusResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes DatabaseUpgradeStatusResponse while preserving unknown fields in Extra.

#### `type DatabaseUpgradeStatusResponseDatabaseUpgradeStatus` (struct)

```go
type DatabaseUpgradeStatusResponseDatabaseUpgradeStatus struct {
	// Error corresponds to the "error" API field.
	Error string `json:"error,omitempty"`
	// InitiatedAt corresponds to the "initiated_at" API field.
	InitiatedAt string `json:"initiated_at"`
	// LatestStatusAt corresponds to the "latest_status_at" API field.
	LatestStatusAt string `json:"latest_status_at"`
	// Progress corresponds to the "progress" API field.
	Progress string `json:"progress,omitempty"`
	// Status corresponds to the "status" API field.
	Status float64 `json:"status"`
	// TargetVersion corresponds to the "target_version" API field.
	TargetVersion string `json:"target_version"`
}
```

DatabaseUpgradeStatusResponseDatabaseUpgradeStatus represents the DatabaseUpgradeStatusResponse.databaseUpgradeStatus payload in the Supabase Management API.

**Campos:**

- `Error` (`string`) — tag ``json:"error,omitempty"``: Error corresponds to the "error" API field.
- `InitiatedAt` (`string`) — tag ``json:"initiated_at"``: InitiatedAt corresponds to the "initiated_at" API field.
- `LatestStatusAt` (`string`) — tag ``json:"latest_status_at"``: LatestStatusAt corresponds to the "latest_status_at" API field.
- `Progress` (`string`) — tag ``json:"progress,omitempty"``: Progress corresponds to the "progress" API field.
- `Status` (`float64`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `TargetVersion` (`string`) — tag ``json:"target_version"``: TargetVersion corresponds to the "target_version" API field.

#### `type DeleteProviderResponse` (struct)

```go
type DeleteProviderResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []DeleteProviderResponseDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *DeleteProviderResponseSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DeleteProviderResponse represents the DeleteProviderResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domains` (`[]DeleteProviderResponseDomainsItem`) — tag ``json:"domains,omitempty"``: Domains corresponds to the "domains" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `SAML` (`*DeleteProviderResponseSAML`) — tag ``json:"saml,omitempty"``: SAML corresponds to the "saml" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x DeleteProviderResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes DeleteProviderResponse merged with any unknown fields preserved in Extra.

```go
func (x *DeleteProviderResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes DeleteProviderResponse while preserving unknown fields in Extra.

#### `type DeleteProviderResponseDomainsItem` (struct)

```go
type DeleteProviderResponseDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}
```

DeleteProviderResponseDomainsItem represents the DeleteProviderResponse.domainsItem payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domain` (`string`) — tag ``json:"domain,omitempty"``: Domain corresponds to the "domain" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.

#### `type DeleteProviderResponseSAML` (struct)

```go
type DeleteProviderResponseSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *DeleteProviderResponseSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope corresponds to the "dedicated_scope" API field.
	DedicatedScope bool `json:"dedicated_scope,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}
```

DeleteProviderResponseSAML represents the DeleteProviderResponse.saml payload in the Supabase Management API.

**Campos:**

- `AttributeMapping` (`*DeleteProviderResponseSAMLAttributeMapping`) — tag ``json:"attribute_mapping,omitempty"``: AttributeMapping corresponds to the "attribute_mapping" API field.
- `DedicatedScope` (`bool`) — tag ``json:"dedicated_scope,omitempty"``: DedicatedScope corresponds to the "dedicated_scope" API field.
- `EntityID` (`string`) — tag ``json:"entity_id"``: EntityID corresponds to the "entity_id" API field.
- `MetadataURL` (`string`) — tag ``json:"metadata_url,omitempty"``: MetadataURL corresponds to the "metadata_url" API field.
- `MetadataXML` (`string`) — tag ``json:"metadata_xml,omitempty"``: MetadataXML corresponds to the "metadata_xml" API field.
- `NameIDFormat` (`string`) — tag ``json:"name_id_format,omitempty"``: NameIDFormat corresponds to the "name_id_format" API field.

#### `type DeleteProviderResponseSAMLAttributeMapping` (struct)

```go
type DeleteProviderResponseSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]DeleteProviderResponseSAMLAttributeMappingKeysValue `json:"keys"`
}
```

DeleteProviderResponseSAMLAttributeMapping represents the DeleteProviderResponseSAML.attribute_mapping payload in the Supabase Management API.

**Campos:**

- `Keys` (`map[string]DeleteProviderResponseSAMLAttributeMappingKeysValue`) — tag ``json:"keys"``: Keys corresponds to the "keys" API field.

#### `type DeleteProviderResponseSAMLAttributeMappingKeysValue` (struct)

```go
type DeleteProviderResponseSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}
```

DeleteProviderResponseSAMLAttributeMappingKeysValue represents the DeleteProviderResponseSAMLAttributeMapping.keysValue payload in the Supabase Management API.

**Campos:**

- `Array` (`bool`) — tag ``json:"array,omitempty"``: Array corresponds to the "array" API field.
- `Default` (`json.RawMessage`) — tag ``json:"default,omitempty"``: Default corresponds to the "default" API field.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Names` (`[]string`) — tag ``json:"names,omitempty"``: Names corresponds to the "names" API field.

#### `type DeleteRolesResponse` (struct)

```go
type DeleteRolesResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DeleteRolesResponse represents the DeleteRolesResponse_Output payload in the Supabase Management API.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x DeleteRolesResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes DeleteRolesResponse merged with any unknown fields preserved in Extra.

```go
func (x *DeleteRolesResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes DeleteRolesResponse while preserving unknown fields in Extra.

#### `type DeployFunctionResponse` (struct)

```go
type DeployFunctionResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt int64 `json:"created_at,omitempty"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt int64 `json:"updated_at,omitempty"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DeployFunctionResponse represents the DeployFunctionResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`int64`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `EntrypointPath` (`string`) — tag ``json:"entrypoint_path,omitempty"``: EntrypointPath corresponds to the "entrypoint_path" API field.
- `EzbrSHA256` (`string`) — tag ``json:"ezbr_sha256,omitempty"``: EzbrSHA256 corresponds to the "ezbr_sha256" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `ImportMap` (`bool`) — tag ``json:"import_map,omitempty"``: ImportMap corresponds to the "import_map" API field.
- `ImportMapPath` (`string`) — tag ``json:"import_map_path,omitempty"``: ImportMapPath corresponds to the "import_map_path" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Slug` (`string`) — tag ``json:"slug"``: Slug corresponds to the "slug" API field.
- `SourceSHA256` (`string`) — tag ``json:"source_sha256,omitempty"``: SourceSHA256 corresponds to the "source_sha256" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`int64`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.
- `VerifyJWT` (`bool`) — tag ``json:"verify_jwt,omitempty"``: VerifyJWT corresponds to the "verify_jwt" API field.
- `Version` (`int64`) — tag ``json:"version"``: Version corresponds to the "version" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x DeployFunctionResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes DeployFunctionResponse merged with any unknown fields preserved in Extra.

```go
func (x *DeployFunctionResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes DeployFunctionResponse while preserving unknown fields in Extra.

#### `type DiskAutoscaleConfig` (struct)

```go
type DiskAutoscaleConfig struct {
	// GrowthPercent is growth percentage for disk autoscaling.
	GrowthPercent int64 `json:"growth_percent,omitempty"`
	// MaxSizeGB is maximum limit the disk size will grow to in GB.
	MaxSizeGB int64 `json:"max_size_gb,omitempty"`
	// MinIncrementGB is minimum increment size for disk autoscaling in GB.
	MinIncrementGB int64 `json:"min_increment_gb,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DiskAutoscaleConfig represents the DiskAutoscaleConfig_Output payload in the Supabase Management API.

**Campos:**

- `GrowthPercent` (`int64`) — tag ``json:"growth_percent,omitempty"``: GrowthPercent is growth percentage for disk autoscaling.
- `MaxSizeGB` (`int64`) — tag ``json:"max_size_gb,omitempty"``: MaxSizeGB is maximum limit the disk size will grow to in GB.
- `MinIncrementGB` (`int64`) — tag ``json:"min_increment_gb,omitempty"``: MinIncrementGB is minimum increment size for disk autoscaling in GB.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x DiskAutoscaleConfig) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes DiskAutoscaleConfig merged with any unknown fields preserved in Extra.

```go
func (x *DiskAutoscaleConfig) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes DiskAutoscaleConfig while preserving unknown fields in Extra.

#### `type DiskRequestBody` (struct)

```go
type DiskRequestBody struct {
	// Attributes corresponds to the "attributes" API field.
	Attributes DiskRequestBodyAttributes `json:"attributes"`
}
```

DiskRequestBody represents the DiskRequestBody payload in the Supabase Management API.

**Campos:**

- `Attributes` (`DiskRequestBodyAttributes`) — tag ``json:"attributes"``: Attributes corresponds to the "attributes" API field.

#### `type DiskRequestBodyAttributes` (struct)

```go
type DiskRequestBodyAttributes struct {
	// IOPS corresponds to the "iops" API field.
	IOPS *int64 `json:"iops,omitempty"`
	// SizeGB corresponds to the "size_gb" API field.
	SizeGB *int64 `json:"size_gb,omitempty"`
	// ThroughputMibps corresponds to the "throughput_mibps" API field.
	ThroughputMibps *int64 `json:"throughput_mibps,omitempty"`
	// Type corresponds to the "type" API field.
	Type *string `json:"type,omitempty"`
}
```

DiskRequestBodyAttributes represents the DiskRequestBody.attributes payload in the Supabase Management API.

**Campos:**

- `IOPS` (`*int64`) — tag ``json:"iops,omitempty"``: IOPS corresponds to the "iops" API field.
- `SizeGB` (`*int64`) — tag ``json:"size_gb,omitempty"``: SizeGB corresponds to the "size_gb" API field.
- `ThroughputMibps` (`*int64`) — tag ``json:"throughput_mibps,omitempty"``: ThroughputMibps corresponds to the "throughput_mibps" API field.
- `Type` (`*string`) — tag ``json:"type,omitempty"``: Type corresponds to the "type" API field.

#### `type DiskResponse` (struct)

```go
type DiskResponse struct {
	// Attributes corresponds to the "attributes" API field.
	Attributes DiskResponseAttributes `json:"attributes"`
	// LastModifiedAt corresponds to the "last_modified_at" API field.
	LastModifiedAt string `json:"last_modified_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DiskResponse represents the DiskResponse_Output payload in the Supabase Management API.

**Campos:**

- `Attributes` (`DiskResponseAttributes`) — tag ``json:"attributes"``: Attributes corresponds to the "attributes" API field.
- `LastModifiedAt` (`string`) — tag ``json:"last_modified_at,omitempty"``: LastModifiedAt corresponds to the "last_modified_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x DiskResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes DiskResponse merged with any unknown fields preserved in Extra.

```go
func (x *DiskResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes DiskResponse while preserving unknown fields in Extra.

#### `type DiskResponseAttributes` (struct)

```go
type DiskResponseAttributes struct {
	// IOPS corresponds to the "iops" API field.
	IOPS int64 `json:"iops,omitempty"`
	// SizeGB corresponds to the "size_gb" API field.
	SizeGB int64 `json:"size_gb,omitempty"`
	// ThroughputMibps corresponds to the "throughput_mibps" API field.
	ThroughputMibps int64 `json:"throughput_mibps,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
}
```

DiskResponseAttributes represents the DiskResponse.attributes payload in the Supabase Management API.

**Campos:**

- `IOPS` (`int64`) — tag ``json:"iops,omitempty"``: IOPS corresponds to the "iops" API field.
- `SizeGB` (`int64`) — tag ``json:"size_gb,omitempty"``: SizeGB corresponds to the "size_gb" API field.
- `ThroughputMibps` (`int64`) — tag ``json:"throughput_mibps,omitempty"``: ThroughputMibps corresponds to the "throughput_mibps" API field.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type corresponds to the "type" API field.

#### `type DiskUtilMetricsResponse` (struct)

```go
type DiskUtilMetricsResponse struct {
	// Metrics corresponds to the "metrics" API field.
	Metrics DiskUtilMetricsResponseMetrics `json:"metrics"`
	// Timestamp corresponds to the "timestamp" API field.
	Timestamp string `json:"timestamp"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

DiskUtilMetricsResponse represents the DiskUtilMetricsResponse_Output payload in the Supabase Management API.

**Campos:**

- `Metrics` (`DiskUtilMetricsResponseMetrics`) — tag ``json:"metrics"``: Metrics corresponds to the "metrics" API field.
- `Timestamp` (`string`) — tag ``json:"timestamp"``: Timestamp corresponds to the "timestamp" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x DiskUtilMetricsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes DiskUtilMetricsResponse merged with any unknown fields preserved in Extra.

```go
func (x *DiskUtilMetricsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes DiskUtilMetricsResponse while preserving unknown fields in Extra.

#### `type DiskUtilMetricsResponseMetrics` (struct)

```go
type DiskUtilMetricsResponseMetrics struct {
	// FsAvailBytes corresponds to the "fs_avail_bytes" API field.
	FsAvailBytes float64 `json:"fs_avail_bytes"`
	// FsSizeBytes corresponds to the "fs_size_bytes" API field.
	FsSizeBytes float64 `json:"fs_size_bytes"`
	// FsUsedBytes corresponds to the "fs_used_bytes" API field.
	FsUsedBytes float64 `json:"fs_used_bytes"`
}
```

DiskUtilMetricsResponseMetrics represents the DiskUtilMetricsResponse.metrics payload in the Supabase Management API.

**Campos:**

- `FsAvailBytes` (`float64`) — tag ``json:"fs_avail_bytes"``: FsAvailBytes corresponds to the "fs_avail_bytes" API field.
- `FsSizeBytes` (`float64`) — tag ``json:"fs_size_bytes"``: FsSizeBytes corresponds to the "fs_size_bytes" API field.
- `FsUsedBytes` (`float64`) — tag ``json:"fs_used_bytes"``: FsUsedBytes corresponds to the "fs_used_bytes" API field.

#### `type DomainsDeleteHostnameConfigParams` (struct)

```go
type DomainsDeleteHostnameConfigParams struct {
	// RemoveAddon sets the "remove_addon" query parameter: If true, also removes the custom domain add-on from the project subscription.
	RemoveAddon string
}
```

DomainsDeleteHostnameConfigParams holds query parameters for [DomainsService.DeleteHostnameConfig].

**Campos:**

- `RemoveAddon` (`string`): RemoveAddon sets the "remove_addon" query parameter: If true, also removes the custom domain add-on from the project subscription.

#### `type DomainsService` (struct)

```go
type DomainsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

DomainsService provides Domains operations on the Supabase Management API.

**Métodos:**

```go
func (s *DomainsService) ActivateCustomHostname(ctx context.Context, ref string) (*UpdateCustomHostnameResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*UpdateCustomHostnameResponse`, `*Response`, `error`

ActivateCustomHostname calls POST /v1/projects/{ref}/custom-hostname/activate: Activates a custom hostname for a project..

```go
func (s *DomainsService) ActivateVanitySubdomainConfig(ctx context.Context, ref string, body VanitySubdomainBody) (*ActivateVanitySubdomainResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body VanitySubdomainBody`
- **Retornos:** `*ActivateVanitySubdomainResponse`, `*Response`, `error`

ActivateVanitySubdomainConfig calls POST /v1/projects/{ref}/vanity-subdomain/activate: Activates a vanity subdomain for a project..

```go
func (s *DomainsService) CheckVanitySubdomainAvailability(ctx context.Context, ref string, body VanitySubdomainBody) (*SubdomainAvailabilityResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body VanitySubdomainBody`
- **Retornos:** `*SubdomainAvailabilityResponse`, `*Response`, `error`

CheckVanitySubdomainAvailability calls POST /v1/projects/{ref}/vanity-subdomain/check-availability: Checks vanity subdomain availability.

```go
func (s *DomainsService) DeactivateVanitySubdomainConfig(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

DeactivateVanitySubdomainConfig calls DELETE /v1/projects/{ref}/vanity-subdomain: Deletes a project's vanity subdomain configuration.

```go
func (s *DomainsService) DeleteHostnameConfig(ctx context.Context, ref string, params *DomainsDeleteHostnameConfigParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *DomainsDeleteHostnameConfigParams`
- **Retornos:** `*Response`, `error`

DeleteHostnameConfig calls DELETE /v1/projects/{ref}/custom-hostname: Deletes a project's custom hostname configuration.

```go
func (s *DomainsService) GetHostnameConfig(ctx context.Context, ref string) (*UpdateCustomHostnameResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*UpdateCustomHostnameResponse`, `*Response`, `error`

GetHostnameConfig calls GET /v1/projects/{ref}/custom-hostname: Gets project's custom hostname config.

```go
func (s *DomainsService) GetVanitySubdomainConfig(ctx context.Context, ref string) (*VanitySubdomainConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*VanitySubdomainConfigResponse`, `*Response`, `error`

GetVanitySubdomainConfig calls GET /v1/projects/{ref}/vanity-subdomain: Gets current vanity subdomain config.

```go
func (s *DomainsService) UpdateHostnameConfig(ctx context.Context, ref string, body UpdateCustomHostnameBody) (*UpdateCustomHostnameResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdateCustomHostnameBody`
- **Retornos:** `*UpdateCustomHostnameResponse`, `*Response`, `error`

UpdateHostnameConfig calls POST /v1/projects/{ref}/custom-hostname/initialize: Updates project's custom hostname configuration.

```go
func (s *DomainsService) VerifyDNSConfig(ctx context.Context, ref string) (*UpdateCustomHostnameResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*UpdateCustomHostnameResponse`, `*Response`, `error`

VerifyDNSConfig calls POST /v1/projects/{ref}/custom-hostname/reverify: Attempts to verify the DNS configuration for project's custom hostname configuration.

#### `type DownloadOptions` (struct)

```go
type DownloadOptions struct {
	// MaxBytes caps the maximum number of bytes read from the stream. When <= 0,
	// the client's configured maxResponseBytes is used.
	MaxBytes int64
}
```

DownloadOptions configures per-call limits for streaming downloads and
Edge Function streaming responses.

**Campos:**

- `MaxBytes` (`int64`): MaxBytes caps the maximum number of bytes read from the stream. When <= 0,

#### `type EdgeFunctionsService` (struct)

```go
type EdgeFunctionsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

EdgeFunctionsService provides Edge Functions operations on the Supabase Management API.

**Métodos:**

```go
func (s *EdgeFunctionsService) BulkUpdateFunctions(ctx context.Context, ref string, body []BulkUpdateFunctionItem) (*BulkUpdateFunctionResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body []BulkUpdateFunctionItem`
- **Retornos:** `*BulkUpdateFunctionResponse`, `*Response`, `error`

BulkUpdateFunctions calls PUT /v1/projects/{ref}/functions: Bulk update functions.

```go
func (s *EdgeFunctionsService) CreateFunction(ctx context.Context, ref string, body CreateFunctionBody, params *FunctionsCreateFunctionParams) (*FunctionResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body CreateFunctionBody`, `params *FunctionsCreateFunctionParams`
- **Retornos:** `*FunctionResponse`, `*Response`, `error`

CreateFunction calls POST /v1/projects/{ref}/functions: Create a function.

```go
func (s *EdgeFunctionsService) CreateFunctionESZIP(ctx context.Context, ref string, eszip []byte, params *FunctionsCreateFunctionParams) (*FunctionResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `eszip []byte`, `params *FunctionsCreateFunctionParams`
- **Retornos:** `*FunctionResponse`, `*Response`, `error`

CreateFunctionESZIP calls POST /v1/projects/{ref}/functions with a raw Brotli-compressed ESZIP binary payload.

```go
func (s *EdgeFunctionsService) DeleteAll(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

DeleteAll calls DELETE /v1/projects/{ref}/functions: Deletes all Edge Functions from a project.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *EdgeFunctionsService) DeleteFunction(ctx context.Context, ref string, functionSlug string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `functionSlug string`
- **Retornos:** `*Response`, `error`

DeleteFunction calls DELETE /v1/projects/{ref}/functions/{function_slug}: Delete a function.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *EdgeFunctionsService) Deploy(ctx context.Context, ref string, metadata FunctionDeployBodyMetadata, files []MultipartFile, params *FunctionsDeployParams) (*DeployFunctionResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `metadata FunctionDeployBodyMetadata`, `files []MultipartFile`, `params *FunctionsDeployParams`
- **Retornos:** `*DeployFunctionResponse`, `*Response`, `error`

Deploy calls POST /v1/projects/{ref}/functions/deploy: Deploy a function.

```go
func (s *EdgeFunctionsService) DownloadBody(ctx context.Context, ref string, functionSlug string) ([]byte, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `functionSlug string`
- **Retornos:** `[]byte`, `*Response`, `error`

DownloadBody calls GET /v1/projects/{ref}/functions/{function_slug}/body: Retrieve a function body.

```go
func (s *EdgeFunctionsService) GetFunction(ctx context.Context, ref string, functionSlug string) (*FunctionSlugResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `functionSlug string`
- **Retornos:** `*FunctionSlugResponse`, `*Response`, `error`

GetFunction calls GET /v1/projects/{ref}/functions/{function_slug}: Retrieve a function.

```go
func (s *EdgeFunctionsService) ListFunctions(ctx context.Context, ref string) ([]FunctionResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `[]FunctionResponse`, `*Response`, `error`

ListFunctions calls GET /v1/projects/{ref}/functions: List all functions.

```go
func (s *EdgeFunctionsService) UpdateFunction(ctx context.Context, ref string, functionSlug string, body UpdateFunctionBodyJSON, params *FunctionsUpdateFunctionParams) (*FunctionSlugResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `functionSlug string`, `body UpdateFunctionBodyJSON`, `params *FunctionsUpdateFunctionParams`
- **Retornos:** `*FunctionSlugResponse`, `*Response`, `error`

UpdateFunction calls PATCH /v1/projects/{ref}/functions/{function_slug}: Update a function.

```go
func (s *EdgeFunctionsService) UpdateFunctionESZIP(ctx context.Context, ref string, functionSlug string, eszip []byte, params *FunctionsUpdateFunctionParams) (*FunctionSlugResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `functionSlug string`, `eszip []byte`, `params *FunctionsUpdateFunctionParams`
- **Retornos:** `*FunctionSlugResponse`, `*Response`, `error`

UpdateFunctionESZIP calls PATCH /v1/projects/{ref}/functions/{function_slug} with a raw Brotli-compressed ESZIP binary payload.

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

#### `type FunctionDeployBody` (struct)

```go
type FunctionDeployBody struct {
	// File corresponds to the "file" API field.
	File []string `json:"file"`
	// Metadata corresponds to the "metadata" API field.
	Metadata FunctionDeployBodyMetadata `json:"metadata"`
}
```

FunctionDeployBody represents the FunctionDeployBody payload in the Supabase Management API.

**Campos:**

- `File` (`[]string`) — tag ``json:"file"``: File corresponds to the "file" API field.
- `Metadata` (`FunctionDeployBodyMetadata`) — tag ``json:"metadata"``: Metadata corresponds to the "metadata" API field.

#### `type FunctionDeployBodyMetadata` (struct)

```go
type FunctionDeployBodyMetadata struct {
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath *string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// StaticPatterns corresponds to the "static_patterns" API field.
	StaticPatterns []string `json:"static_patterns,omitempty"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT *bool `json:"verify_jwt,omitempty"`
}
```

FunctionDeployBodyMetadata represents the FunctionDeployBody.metadata payload in the Supabase Management API.

**Campos:**

- `EntrypointPath` (`string`) — tag ``json:"entrypoint_path"``: EntrypointPath corresponds to the "entrypoint_path" API field.
- `ImportMapPath` (`*string`) — tag ``json:"import_map_path,omitempty"``: ImportMapPath corresponds to the "import_map_path" API field.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `StaticPatterns` (`[]string`) — tag ``json:"static_patterns,omitempty"``: StaticPatterns corresponds to the "static_patterns" API field.
- `VerifyJWT` (`*bool`) — tag ``json:"verify_jwt,omitempty"``: VerifyJWT corresponds to the "verify_jwt" API field.

#### `type FunctionResponse` (struct)

```go
type FunctionResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt int64 `json:"created_at"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt int64 `json:"updated_at"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FunctionResponse represents the FunctionResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`int64`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `EntrypointPath` (`string`) — tag ``json:"entrypoint_path,omitempty"``: EntrypointPath corresponds to the "entrypoint_path" API field.
- `EzbrSHA256` (`string`) — tag ``json:"ezbr_sha256,omitempty"``: EzbrSHA256 corresponds to the "ezbr_sha256" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `ImportMap` (`bool`) — tag ``json:"import_map,omitempty"``: ImportMap corresponds to the "import_map" API field.
- `ImportMapPath` (`string`) — tag ``json:"import_map_path,omitempty"``: ImportMapPath corresponds to the "import_map_path" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Slug` (`string`) — tag ``json:"slug"``: Slug corresponds to the "slug" API field.
- `SourceSHA256` (`string`) — tag ``json:"source_sha256,omitempty"``: SourceSHA256 corresponds to the "source_sha256" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`int64`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `VerifyJWT` (`bool`) — tag ``json:"verify_jwt,omitempty"``: VerifyJWT corresponds to the "verify_jwt" API field.
- `Version` (`int64`) — tag ``json:"version"``: Version corresponds to the "version" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x FunctionResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes FunctionResponse merged with any unknown fields preserved in Extra.

```go
func (x *FunctionResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes FunctionResponse while preserving unknown fields in Extra.

#### `type FunctionSlugResponse` (struct)

```go
type FunctionSlugResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt int64 `json:"created_at"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt int64 `json:"updated_at"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

FunctionSlugResponse represents the FunctionSlugResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`int64`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `EntrypointPath` (`string`) — tag ``json:"entrypoint_path,omitempty"``: EntrypointPath corresponds to the "entrypoint_path" API field.
- `EzbrSHA256` (`string`) — tag ``json:"ezbr_sha256,omitempty"``: EzbrSHA256 corresponds to the "ezbr_sha256" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `ImportMap` (`bool`) — tag ``json:"import_map,omitempty"``: ImportMap corresponds to the "import_map" API field.
- `ImportMapPath` (`string`) — tag ``json:"import_map_path,omitempty"``: ImportMapPath corresponds to the "import_map_path" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Slug` (`string`) — tag ``json:"slug"``: Slug corresponds to the "slug" API field.
- `SourceSHA256` (`string`) — tag ``json:"source_sha256,omitempty"``: SourceSHA256 corresponds to the "source_sha256" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`int64`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `VerifyJWT` (`bool`) — tag ``json:"verify_jwt,omitempty"``: VerifyJWT corresponds to the "verify_jwt" API field.
- `Version` (`int64`) — tag ``json:"version"``: Version corresponds to the "version" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x FunctionSlugResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes FunctionSlugResponse merged with any unknown fields preserved in Extra.

```go
func (x *FunctionSlugResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes FunctionSlugResponse while preserving unknown fields in Extra.

#### `type FunctionsClient` (struct)

```go
type FunctionsClient struct {
	// tr is the isolated HTTP transport for Edge Function invocations.
	tr *transport
}
```

FunctionsClient is a safe-for-concurrent-use client for invoking Supabase
Edge Functions at /functions/v1/{slug}. It works against both Supabase Cloud
project URLs (https://<ref>.supabase.co) and self-hosted instances.

FunctionsClient authenticates exclusively with a project API key sent in the
"apikey" header (and an optional user JWT in "Authorization: Bearer"). It
never accepts Management API Personal Access Tokens.

**Construtores:**

```go
func NewFunctionsClient(opts ...ProjectOption) (*FunctionsClient, error)
```

- **Parâmetros:** `opts ...ProjectOption`
- **Retornos:** `*FunctionsClient`, `error`

NewFunctionsClient constructs a new [FunctionsClient]. Both a project base
URL ([WithProjectURL] or [WithBaseURL]) and a project API key ([WithAPIKey])
are required.

```go
func NewFunctionsClientFromEnv(opts ...ProjectOption) (*FunctionsClient, error)
```

- **Parâmetros:** `opts ...ProjectOption`
- **Retornos:** `*FunctionsClient`, `error`

NewFunctionsClientFromEnv constructs a [FunctionsClient] from
SUPABASE_PROJECT_URL, SUPABASE_API_KEY, SUPABASE_USER_TOKEN, and
SUPABASE_TIMEOUT. Explicit options in opts take precedence over environment
variables.

**Métodos:**

```go
func (f *FunctionsClient) InvokeBytes(ctx context.Context, slug string, opts *InvokeOptions) ([]byte, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `opts *InvokeOptions`
- **Retornos:** `[]byte`, `*Response`, `error`

InvokeBytes invokes the Edge Function at /functions/v1/{slug} and returns
the raw response body bytes.

Invocations are never retried automatically.

```go
func (f *FunctionsClient) InvokeJSON(ctx context.Context, slug string, opts *InvokeOptions, out any) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `opts *InvokeOptions`, `out any`
- **Retornos:** `*Response`, `error`

InvokeJSON invokes the Edge Function at /functions/v1/{slug} and decodes the
JSON response into out (if out is non-nil).

Invocations are never retried automatically because Edge Functions execute
arbitrary server-side logic.

```go
func (f *FunctionsClient) InvokeStream(ctx context.Context, slug string, opts *InvokeOptions) (io.ReadCloser, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `opts *InvokeOptions`
- **Retornos:** `io.ReadCloser`, `*Response`, `error`

InvokeStream invokes the Edge Function at /functions/v1/{slug} and returns
the response body as an [io.ReadCloser] protected by an inactivity timeout
and optional per-call [DownloadOptions.MaxBytes] limit. Callers must close
the returned stream.

Invocations are never retried automatically.

```go
func (f *FunctionsClient) InvokeText(ctx context.Context, slug string, opts *InvokeOptions) (string, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `opts *InvokeOptions`
- **Retornos:** `string`, `*Response`, `error`

InvokeText invokes the Edge Function at /functions/v1/{slug} and returns the
response body as text.

Invocations are never retried automatically.

#### `type FunctionsCreateFunctionParams` (struct)

```go
type FunctionsCreateFunctionParams struct {
	// Slug sets the "slug" query parameter.
	Slug string
	// Name sets the "name" query parameter.
	Name string
	// VerifyJWT sets the "verify_jwt" query parameter.
	VerifyJWT string
	// ImportMap sets the "import_map" query parameter.
	ImportMap string
	// EntrypointPath sets the "entrypoint_path" query parameter.
	EntrypointPath string
	// ImportMapPath sets the "import_map_path" query parameter.
	ImportMapPath string
	// SourceSHA256 sets the "source_sha256" query parameter.
	SourceSHA256 string
	// EzbrSHA256 sets the "ezbr_sha256" query parameter.
	EzbrSHA256 string
}
```

FunctionsCreateFunctionParams holds query parameters for [EdgeFunctionsService.CreateFunction].

**Campos:**

- `Slug` (`string`): Slug sets the "slug" query parameter.
- `Name` (`string`): Name sets the "name" query parameter.
- `VerifyJWT` (`string`): VerifyJWT sets the "verify_jwt" query parameter.
- `ImportMap` (`string`): ImportMap sets the "import_map" query parameter.
- `EntrypointPath` (`string`): EntrypointPath sets the "entrypoint_path" query parameter.
- `ImportMapPath` (`string`): ImportMapPath sets the "import_map_path" query parameter.
- `SourceSHA256` (`string`): SourceSHA256 sets the "source_sha256" query parameter.
- `EzbrSHA256` (`string`): EzbrSHA256 sets the "ezbr_sha256" query parameter.

#### `type FunctionsDeployParams` (struct)

```go
type FunctionsDeployParams struct {
	// Slug sets the "slug" query parameter.
	Slug string
	// BundleOnly sets the "bundleOnly" query parameter.
	BundleOnly string
	// ForceBundle sets the "forceBundle" query parameter: forces bundle generation regardless of source changes Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	ForceBundle string
}
```

FunctionsDeployParams holds query parameters for [EdgeFunctionsService.Deploy].

**Campos:**

- `Slug` (`string`): Slug sets the "slug" query parameter.
- `BundleOnly` (`string`): BundleOnly sets the "bundleOnly" query parameter.
- `ForceBundle` (`string`): ForceBundle sets the "forceBundle" query parameter: forces bundle generation regardless of source changes Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.

#### `type FunctionsUpdateFunctionParams` (struct)

```go
type FunctionsUpdateFunctionParams struct {
	// Slug sets the "slug" query parameter.
	Slug string
	// Name sets the "name" query parameter.
	Name string
	// VerifyJWT sets the "verify_jwt" query parameter.
	VerifyJWT string
	// ImportMap sets the "import_map" query parameter.
	ImportMap string
	// EntrypointPath sets the "entrypoint_path" query parameter.
	EntrypointPath string
	// ImportMapPath sets the "import_map_path" query parameter.
	ImportMapPath string
	// SourceSHA256 sets the "source_sha256" query parameter.
	SourceSHA256 string
	// EzbrSHA256 sets the "ezbr_sha256" query parameter.
	EzbrSHA256 string
}
```

FunctionsUpdateFunctionParams holds query parameters for [EdgeFunctionsService.UpdateFunction].

**Campos:**

- `Slug` (`string`): Slug sets the "slug" query parameter.
- `Name` (`string`): Name sets the "name" query parameter.
- `VerifyJWT` (`string`): VerifyJWT sets the "verify_jwt" query parameter.
- `ImportMap` (`string`): ImportMap sets the "import_map" query parameter.
- `EntrypointPath` (`string`): EntrypointPath sets the "entrypoint_path" query parameter.
- `ImportMapPath` (`string`): ImportMapPath sets the "import_map_path" query parameter.
- `SourceSHA256` (`string`): SourceSHA256 sets the "source_sha256" query parameter.
- `EzbrSHA256` (`string`): EzbrSHA256 sets the "ezbr_sha256" query parameter.

#### `type GetMigrationResponse` (struct)

```go
type GetMigrationResponse struct {
	// CreatedBy corresponds to the "created_by" API field.
	CreatedBy string `json:"created_by,omitempty"`
	// IdempotencyKey corresponds to the "idempotency_key" API field.
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Rollback corresponds to the "rollback" API field.
	Rollback []string `json:"rollback,omitempty"`
	// Statements corresponds to the "statements" API field.
	Statements []string `json:"statements,omitempty"`
	// Version corresponds to the "version" API field.
	Version string `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

GetMigrationResponse represents the V1GetMigrationResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``: CreatedBy corresponds to the "created_by" API field.
- `IdempotencyKey` (`string`) — tag ``json:"idempotency_key,omitempty"``: IdempotencyKey corresponds to the "idempotency_key" API field.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Rollback` (`[]string`) — tag ``json:"rollback,omitempty"``: Rollback corresponds to the "rollback" API field.
- `Statements` (`[]string`) — tag ``json:"statements,omitempty"``: Statements corresponds to the "statements" API field.
- `Version` (`string`) — tag ``json:"version"``: Version corresponds to the "version" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x GetMigrationResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes GetMigrationResponse merged with any unknown fields preserved in Extra.

```go
func (x *GetMigrationResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes GetMigrationResponse while preserving unknown fields in Extra.

#### `type GetProjectAvailableRestoreVersionsResponse` (struct)

```go
type GetProjectAvailableRestoreVersionsResponse struct {
	// AvailableVersions corresponds to the "available_versions" API field.
	AvailableVersions []GetProjectAvailableRestoreVersionsResponseAvailableVersionsItem `json:"available_versions"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

GetProjectAvailableRestoreVersionsResponse represents the GetProjectAvailableRestoreVersionsResponse_Output payload in the Supabase Management API.

**Campos:**

- `AvailableVersions` (`[]GetProjectAvailableRestoreVersionsResponseAvailableVersionsItem`) — tag ``json:"available_versions"``: AvailableVersions corresponds to the "available_versions" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x GetProjectAvailableRestoreVersionsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes GetProjectAvailableRestoreVersionsResponse merged with any unknown fields preserved in Extra.

```go
func (x *GetProjectAvailableRestoreVersionsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes GetProjectAvailableRestoreVersionsResponse while preserving unknown fields in Extra.

#### `type GetProjectAvailableRestoreVersionsResponseAvailableVersionsItem` (struct)

```go
type GetProjectAvailableRestoreVersionsResponseAvailableVersionsItem struct {
	// PostgresEngine corresponds to the "postgres_engine" API field.
	PostgresEngine string `json:"postgres_engine"`
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel string `json:"release_channel"`
	// Version corresponds to the "version" API field.
	Version string `json:"version"`
}
```

GetProjectAvailableRestoreVersionsResponseAvailableVersionsItem represents the GetProjectAvailableRestoreVersionsResponse.available_versionsItem payload in the Supabase Management API.

**Campos:**

- `PostgresEngine` (`string`) — tag ``json:"postgres_engine"``: PostgresEngine corresponds to the "postgres_engine" API field.
- `ReleaseChannel` (`string`) — tag ``json:"release_channel"``: ReleaseChannel corresponds to the "release_channel" API field.
- `Version` (`string`) — tag ``json:"version"``: Version corresponds to the "version" API field.

#### `type GetProjectDBMetadataResponse` (struct)

```go
type GetProjectDBMetadataResponse struct {
	// Databases corresponds to the "databases" API field.
	Databases []GetProjectDBMetadataResponseDatabasesItem `json:"databases"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

GetProjectDBMetadataResponse represents the GetProjectDbMetadataResponse_Output payload in the Supabase Management API.

**Campos:**

- `Databases` (`[]GetProjectDBMetadataResponseDatabasesItem`) — tag ``json:"databases"``: Databases corresponds to the "databases" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x GetProjectDBMetadataResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes GetProjectDBMetadataResponse merged with any unknown fields preserved in Extra.

```go
func (x *GetProjectDBMetadataResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes GetProjectDBMetadataResponse while preserving unknown fields in Extra.

#### `type GetProjectDBMetadataResponseDatabasesItem` (struct)

```go
type GetProjectDBMetadataResponseDatabasesItem struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Schemas corresponds to the "schemas" API field.
	Schemas []GetProjectDBMetadataResponseDatabasesItemSchemasItem `json:"schemas"`
}
```

GetProjectDBMetadataResponseDatabasesItem represents the GetProjectDBMetadataResponse.databasesItem payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Schemas` (`[]GetProjectDBMetadataResponseDatabasesItemSchemasItem`) — tag ``json:"schemas"``: Schemas corresponds to the "schemas" API field.

#### `type GetProjectDBMetadataResponseDatabasesItemSchemasItem` (struct)

```go
type GetProjectDBMetadataResponseDatabasesItemSchemasItem struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}
```

GetProjectDBMetadataResponseDatabasesItemSchemasItem represents the GetProjectDBMetadataResponseDatabasesItem.schemasItem payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.

#### `type GetProviderResponse` (struct)

```go
type GetProviderResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []GetProviderResponseDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *GetProviderResponseSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

GetProviderResponse represents the GetProviderResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domains` (`[]GetProviderResponseDomainsItem`) — tag ``json:"domains,omitempty"``: Domains corresponds to the "domains" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `SAML` (`*GetProviderResponseSAML`) — tag ``json:"saml,omitempty"``: SAML corresponds to the "saml" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x GetProviderResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes GetProviderResponse merged with any unknown fields preserved in Extra.

```go
func (x *GetProviderResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes GetProviderResponse while preserving unknown fields in Extra.

#### `type GetProviderResponseDomainsItem` (struct)

```go
type GetProviderResponseDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}
```

GetProviderResponseDomainsItem represents the GetProviderResponse.domainsItem payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domain` (`string`) — tag ``json:"domain,omitempty"``: Domain corresponds to the "domain" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.

#### `type GetProviderResponseSAML` (struct)

```go
type GetProviderResponseSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *GetProviderResponseSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope corresponds to the "dedicated_scope" API field.
	DedicatedScope bool `json:"dedicated_scope,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}
```

GetProviderResponseSAML represents the GetProviderResponse.saml payload in the Supabase Management API.

**Campos:**

- `AttributeMapping` (`*GetProviderResponseSAMLAttributeMapping`) — tag ``json:"attribute_mapping,omitempty"``: AttributeMapping corresponds to the "attribute_mapping" API field.
- `DedicatedScope` (`bool`) — tag ``json:"dedicated_scope,omitempty"``: DedicatedScope corresponds to the "dedicated_scope" API field.
- `EntityID` (`string`) — tag ``json:"entity_id"``: EntityID corresponds to the "entity_id" API field.
- `MetadataURL` (`string`) — tag ``json:"metadata_url,omitempty"``: MetadataURL corresponds to the "metadata_url" API field.
- `MetadataXML` (`string`) — tag ``json:"metadata_xml,omitempty"``: MetadataXML corresponds to the "metadata_xml" API field.
- `NameIDFormat` (`string`) — tag ``json:"name_id_format,omitempty"``: NameIDFormat corresponds to the "name_id_format" API field.

#### `type GetProviderResponseSAMLAttributeMapping` (struct)

```go
type GetProviderResponseSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]GetProviderResponseSAMLAttributeMappingKeysValue `json:"keys"`
}
```

GetProviderResponseSAMLAttributeMapping represents the GetProviderResponseSAML.attribute_mapping payload in the Supabase Management API.

**Campos:**

- `Keys` (`map[string]GetProviderResponseSAMLAttributeMappingKeysValue`) — tag ``json:"keys"``: Keys corresponds to the "keys" API field.

#### `type GetProviderResponseSAMLAttributeMappingKeysValue` (struct)

```go
type GetProviderResponseSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}
```

GetProviderResponseSAMLAttributeMappingKeysValue represents the GetProviderResponseSAMLAttributeMapping.keysValue payload in the Supabase Management API.

**Campos:**

- `Array` (`bool`) — tag ``json:"array,omitempty"``: Array corresponds to the "array" API field.
- `Default` (`json.RawMessage`) — tag ``json:"default,omitempty"``: Default corresponds to the "default" API field.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Names` (`[]string`) — tag ``json:"names,omitempty"``: Names corresponds to the "names" API field.

#### `type GetUsageAPICountResponse` (struct)

```go
type GetUsageAPICountResponse struct {
	// Error corresponds to the "error" API field.
	Error *AnalyticsError `json:"error,omitempty"`
	// Result corresponds to the "result" API field.
	Result []GetUsageAPICountResponseResultItem `json:"result,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

GetUsageAPICountResponse represents the V1GetUsageApiCountResponse_Output payload in the Supabase Management API.

**Campos:**

- `Error` (`*AnalyticsError`) — tag ``json:"error,omitempty"``: Error corresponds to the "error" API field.
- `Result` (`[]GetUsageAPICountResponseResultItem`) — tag ``json:"result,omitempty"``: Result corresponds to the "result" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x GetUsageAPICountResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes GetUsageAPICountResponse merged with any unknown fields preserved in Extra.

```go
func (x *GetUsageAPICountResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes GetUsageAPICountResponse while preserving unknown fields in Extra.

#### `type GetUsageAPICountResponseResultItem` (struct)

```go
type GetUsageAPICountResponseResultItem struct {
	// Timestamp corresponds to the "timestamp" API field.
	Timestamp string `json:"timestamp"`
	// TotalAuthRequests corresponds to the "total_auth_requests" API field.
	TotalAuthRequests float64 `json:"total_auth_requests"`
	// TotalRealtimeRequests corresponds to the "total_realtime_requests" API field.
	TotalRealtimeRequests float64 `json:"total_realtime_requests"`
	// TotalRestRequests corresponds to the "total_rest_requests" API field.
	TotalRestRequests float64 `json:"total_rest_requests"`
	// TotalStorageRequests corresponds to the "total_storage_requests" API field.
	TotalStorageRequests float64 `json:"total_storage_requests"`
}
```

GetUsageAPICountResponseResultItem represents the GetUsageAPICountResponse.resultItem payload in the Supabase Management API.

**Campos:**

- `Timestamp` (`string`) — tag ``json:"timestamp"``: Timestamp corresponds to the "timestamp" API field.
- `TotalAuthRequests` (`float64`) — tag ``json:"total_auth_requests"``: TotalAuthRequests corresponds to the "total_auth_requests" API field.
- `TotalRealtimeRequests` (`float64`) — tag ``json:"total_realtime_requests"``: TotalRealtimeRequests corresponds to the "total_realtime_requests" API field.
- `TotalRestRequests` (`float64`) — tag ``json:"total_rest_requests"``: TotalRestRequests corresponds to the "total_rest_requests" API field.
- `TotalStorageRequests` (`float64`) — tag ``json:"total_storage_requests"``: TotalStorageRequests corresponds to the "total_storage_requests" API field.

#### `type GetUsageAPIRequestsCountResponse` (struct)

```go
type GetUsageAPIRequestsCountResponse struct {
	// Error corresponds to the "error" API field.
	Error *AnalyticsError `json:"error,omitempty"`
	// Result corresponds to the "result" API field.
	Result []GetUsageAPIRequestsCountResponseResultItem `json:"result,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

GetUsageAPIRequestsCountResponse represents the V1GetUsageApiRequestsCountResponse_Output payload in the Supabase Management API.

**Campos:**

- `Error` (`*AnalyticsError`) — tag ``json:"error,omitempty"``: Error corresponds to the "error" API field.
- `Result` (`[]GetUsageAPIRequestsCountResponseResultItem`) — tag ``json:"result,omitempty"``: Result corresponds to the "result" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x GetUsageAPIRequestsCountResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes GetUsageAPIRequestsCountResponse merged with any unknown fields preserved in Extra.

```go
func (x *GetUsageAPIRequestsCountResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes GetUsageAPIRequestsCountResponse while preserving unknown fields in Extra.

#### `type GetUsageAPIRequestsCountResponseResultItem` (struct)

```go
type GetUsageAPIRequestsCountResponseResultItem struct {
	// Count corresponds to the "count" API field.
	Count float64 `json:"count"`
}
```

GetUsageAPIRequestsCountResponseResultItem represents the GetUsageAPIRequestsCountResponse.resultItem payload in the Supabase Management API.

**Campos:**

- `Count` (`float64`) — tag ``json:"count"``: Count corresponds to the "count" API field.

#### `type InviteExternalUserJITAccessBody` (struct)

```go
type InviteExternalUserJITAccessBody struct {
	// Email corresponds to the "email" API field.
	Email string `json:"email"`
	// Roles corresponds to the "roles" API field.
	Roles []InviteExternalUserJITAccessBodyRolesItem `json:"roles"`
}
```

InviteExternalUserJITAccessBody represents the InviteExternalUserJitAccessBody payload in the Supabase Management API.

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email corresponds to the "email" API field.
- `Roles` (`[]InviteExternalUserJITAccessBodyRolesItem`) — tag ``json:"roles"``: Roles corresponds to the "roles" API field.

**Métodos:**

```go
func (x InviteExternalUserJITAccessBody) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes InviteExternalUserJITAccessBody ensuring required Roles
never serializes as JSON null without mutating the caller's value.

#### `type InviteExternalUserJITAccessBodyRolesItem` (struct)

```go
type InviteExternalUserJITAccessBodyRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *InviteExternalUserJITAccessBodyRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly *bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt *float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}
```

InviteExternalUserJITAccessBodyRolesItem represents the InviteExternalUserJITAccessBody.rolesItem payload in the Supabase Management API.

**Campos:**

- `AllowedNetworks` (`*InviteExternalUserJITAccessBodyRolesItemAllowedNetworks`) — tag ``json:"allowed_networks,omitempty"``: AllowedNetworks corresponds to the "allowed_networks" API field.
- `BranchesOnly` (`*bool`) — tag ``json:"branches_only,omitempty"``: BranchesOnly corresponds to the "branches_only" API field.
- `ExpiresAt` (`*float64`) — tag ``json:"expires_at,omitempty"``: ExpiresAt corresponds to the "expires_at" API field.
- `Role` (`string`) — tag ``json:"role"``: Role corresponds to the "role" API field.

#### `type InviteExternalUserJITAccessBodyRolesItemAllowedNetworks` (struct)

```go
type InviteExternalUserJITAccessBodyRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}
```

InviteExternalUserJITAccessBodyRolesItemAllowedNetworks represents the InviteExternalUserJITAccessBodyRolesItem.allowed_networks payload in the Supabase Management API.

**Campos:**

- `AllowedCIDRS` (`[]InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem`) — tag ``json:"allowed_cidrs,omitempty"``: AllowedCIDRS corresponds to the "allowed_cidrs" API field.
- `AllowedCIDRSV6` (`[]InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item`) — tag ``json:"allowed_cidrs_v6,omitempty"``: AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.

#### `type InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem` (struct)

```go
type InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem represents the InviteExternalUserJITAccessBodyRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item` (struct)

```go
type InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item represents the InviteExternalUserJITAccessBodyRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type InviteExternalUserJITResponse` (struct)

```go
type InviteExternalUserJITResponse struct {
	// Email corresponds to the "email" API field.
	Email string `json:"email"`
	// InviteID corresponds to the "invite_id" API field.
	InviteID string `json:"invite_id"`
	// UserRoles corresponds to the "user_roles" API field.
	UserRoles []InviteExternalUserJITResponseUserRolesItem `json:"user_roles"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

InviteExternalUserJITResponse represents the InviteExternalUserJitResponse_Output payload in the Supabase Management API.

**Campos:**

- `Email` (`string`) — tag ``json:"email"``: Email corresponds to the "email" API field.
- `InviteID` (`string`) — tag ``json:"invite_id"``: InviteID corresponds to the "invite_id" API field.
- `UserRoles` (`[]InviteExternalUserJITResponseUserRolesItem`) — tag ``json:"user_roles"``: UserRoles corresponds to the "user_roles" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x InviteExternalUserJITResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes InviteExternalUserJITResponse merged with any unknown fields preserved in Extra.

```go
func (x *InviteExternalUserJITResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes InviteExternalUserJITResponse while preserving unknown fields in Extra.

#### `type InviteExternalUserJITResponseUserRolesItem` (struct)

```go
type InviteExternalUserJITResponseUserRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *InviteExternalUserJITResponseUserRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}
```

InviteExternalUserJITResponseUserRolesItem represents the InviteExternalUserJITResponse.user_rolesItem payload in the Supabase Management API.

**Campos:**

- `AllowedNetworks` (`*InviteExternalUserJITResponseUserRolesItemAllowedNetworks`) — tag ``json:"allowed_networks,omitempty"``: AllowedNetworks corresponds to the "allowed_networks" API field.
- `BranchesOnly` (`bool`) — tag ``json:"branches_only,omitempty"``: BranchesOnly corresponds to the "branches_only" API field.
- `ExpiresAt` (`float64`) — tag ``json:"expires_at,omitempty"``: ExpiresAt corresponds to the "expires_at" API field.
- `Role` (`string`) — tag ``json:"role"``: Role corresponds to the "role" API field.

#### `type InviteExternalUserJITResponseUserRolesItemAllowedNetworks` (struct)

```go
type InviteExternalUserJITResponseUserRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}
```

InviteExternalUserJITResponseUserRolesItemAllowedNetworks represents the InviteExternalUserJITResponseUserRolesItem.allowed_networks payload in the Supabase Management API.

**Campos:**

- `AllowedCIDRS` (`[]InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSItem`) — tag ``json:"allowed_cidrs,omitempty"``: AllowedCIDRS corresponds to the "allowed_cidrs" API field.
- `AllowedCIDRSV6` (`[]InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item`) — tag ``json:"allowed_cidrs_v6,omitempty"``: AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.

#### `type InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSItem` (struct)

```go
type InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSItem represents the InviteExternalUserJITResponseUserRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item` (struct)

```go
type InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item represents the InviteExternalUserJITResponseUserRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type InvokeOptions` (struct)

```go
type InvokeOptions struct {
	// Method is the HTTP method used to invoke the function. Defaults to POST.
	Method string
	// Path is an optional sub-path appended after /functions/v1/{slug} (for
	// example, "v2/orders/42"). Each segment is validated and URL-escaped
	// individually; empty middle segments ("//"), ".", and ".." are rejected.
	Path string
	// Query holds optional query string parameters appended to the function URL.
	Query url.Values
	// Headers holds optional per-invocation HTTP headers. Authorization and apikey
	// cannot be overridden here; configure them on [NewFunctionsClient].
	Headers http.Header
	// Body is an optional Go value marshaled as JSON when RawBody and StreamBody
	// are not set.
	Body any
	// RawBody is an optional pre-encoded request payload (text or binary).
	RawBody []byte
	// StreamBody is an optional streaming request body used by
	// [FunctionsClient.InvokeStream].
	StreamBody io.Reader
	// ContentType sets the Content-Type header when RawBody or StreamBody is set.
	ContentType string
	// Download configures per-call streaming limits for [FunctionsClient.InvokeStream].
	Download *DownloadOptions
}
```

InvokeOptions configures a single Edge Function invocation via
[FunctionsClient].

**Campos:**

- `Method` (`string`): Method is the HTTP method used to invoke the function. Defaults to POST.
- `Path` (`string`): Path is an optional sub-path appended after /functions/v1/{slug} (for
- `Query` (`url.Values`): Query holds optional query string parameters appended to the function URL.
- `Headers` (`http.Header`): Headers holds optional per-invocation HTTP headers. Authorization and apikey
- `Body` (`any`): Body is an optional Go value marshaled as JSON when RawBody and StreamBody
- `RawBody` (`[]byte`): RawBody is an optional pre-encoded request payload (text or binary).
- `StreamBody` (`io.Reader`): StreamBody is an optional streaming request body used by
- `ContentType` (`string`): ContentType sets the Content-Type header when RawBody or StreamBody is set.
- `Download` (`*DownloadOptions`): Download configures per-call streaming limits for [FunctionsClient.InvokeStream].

#### `type JITAccessRequestRequest` (struct)

```go
type JITAccessRequestRequest struct {
	// State corresponds to the "state" API field.
	State string `json:"state"`
}
```

JITAccessRequestRequest represents the JitAccessRequestRequest payload in the Supabase Management API.

**Campos:**

- `State` (`string`) — tag ``json:"state"``: State corresponds to the "state" API field.

#### `type JITAccessResponse` (struct)

```go
type JITAccessResponse struct {
	// UserID corresponds to the "user_id" API field.
	UserID string `json:"user_id,omitempty"`
	// UserRoles corresponds to the "user_roles" API field.
	UserRoles []JITAccessResponseUserRolesItem `json:"user_roles"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

JITAccessResponse represents the JitAccessResponse_Output payload in the Supabase Management API.

**Campos:**

- `UserID` (`string`) — tag ``json:"user_id,omitempty"``: UserID corresponds to the "user_id" API field.
- `UserRoles` (`[]JITAccessResponseUserRolesItem`) — tag ``json:"user_roles"``: UserRoles corresponds to the "user_roles" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x JITAccessResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes JITAccessResponse merged with any unknown fields preserved in Extra.

```go
func (x *JITAccessResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes JITAccessResponse while preserving unknown fields in Extra.

#### `type JITAccessResponseUserRolesItem` (struct)

```go
type JITAccessResponseUserRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *JITAccessResponseUserRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}
```

JITAccessResponseUserRolesItem represents the JITAccessResponse.user_rolesItem payload in the Supabase Management API.

**Campos:**

- `AllowedNetworks` (`*JITAccessResponseUserRolesItemAllowedNetworks`) — tag ``json:"allowed_networks,omitempty"``: AllowedNetworks corresponds to the "allowed_networks" API field.
- `BranchesOnly` (`bool`) — tag ``json:"branches_only,omitempty"``: BranchesOnly corresponds to the "branches_only" API field.
- `ExpiresAt` (`float64`) — tag ``json:"expires_at,omitempty"``: ExpiresAt corresponds to the "expires_at" API field.
- `Role` (`string`) — tag ``json:"role"``: Role corresponds to the "role" API field.

#### `type JITAccessResponseUserRolesItemAllowedNetworks` (struct)

```go
type JITAccessResponseUserRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}
```

JITAccessResponseUserRolesItemAllowedNetworks represents the JITAccessResponseUserRolesItem.allowed_networks payload in the Supabase Management API.

**Campos:**

- `AllowedCIDRS` (`[]JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSItem`) — tag ``json:"allowed_cidrs,omitempty"``: AllowedCIDRS corresponds to the "allowed_cidrs" API field.
- `AllowedCIDRSV6` (`[]JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item`) — tag ``json:"allowed_cidrs_v6,omitempty"``: AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.

#### `type JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSItem` (struct)

```go
type JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSItem represents the JITAccessResponseUserRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item` (struct)

```go
type JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item represents the JITAccessResponseUserRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type JITAuthorizeAccessResponse` (struct)

```go
type JITAuthorizeAccessResponse struct {
	// Act corresponds to the "act" API field.
	Act string `json:"act,omitempty"`
	// UserID corresponds to the "user_id" API field.
	UserID string `json:"user_id,omitempty"`
	// UserRole corresponds to the "user_role" API field.
	UserRole JITAuthorizeAccessResponseUserRole `json:"user_role"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

JITAuthorizeAccessResponse represents the JitAuthorizeAccessResponse_Output payload in the Supabase Management API.

**Campos:**

- `Act` (`string`) — tag ``json:"act,omitempty"``: Act corresponds to the "act" API field.
- `UserID` (`string`) — tag ``json:"user_id,omitempty"``: UserID corresponds to the "user_id" API field.
- `UserRole` (`JITAuthorizeAccessResponseUserRole`) — tag ``json:"user_role"``: UserRole corresponds to the "user_role" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x JITAuthorizeAccessResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes JITAuthorizeAccessResponse merged with any unknown fields preserved in Extra.

```go
func (x *JITAuthorizeAccessResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes JITAuthorizeAccessResponse while preserving unknown fields in Extra.

#### `type JITAuthorizeAccessResponseUserRole` (struct)

```go
type JITAuthorizeAccessResponseUserRole struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *JITAuthorizeAccessResponseUserRoleAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}
```

JITAuthorizeAccessResponseUserRole represents the JITAuthorizeAccessResponse.user_role payload in the Supabase Management API.

**Campos:**

- `AllowedNetworks` (`*JITAuthorizeAccessResponseUserRoleAllowedNetworks`) — tag ``json:"allowed_networks,omitempty"``: AllowedNetworks corresponds to the "allowed_networks" API field.
- `BranchesOnly` (`bool`) — tag ``json:"branches_only,omitempty"``: BranchesOnly corresponds to the "branches_only" API field.
- `ExpiresAt` (`float64`) — tag ``json:"expires_at,omitempty"``: ExpiresAt corresponds to the "expires_at" API field.
- `Role` (`string`) — tag ``json:"role"``: Role corresponds to the "role" API field.

#### `type JITAuthorizeAccessResponseUserRoleAllowedNetworks` (struct)

```go
type JITAuthorizeAccessResponseUserRoleAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}
```

JITAuthorizeAccessResponseUserRoleAllowedNetworks represents the JITAuthorizeAccessResponseUserRole.allowed_networks payload in the Supabase Management API.

**Campos:**

- `AllowedCIDRS` (`[]JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSItem`) — tag ``json:"allowed_cidrs,omitempty"``: AllowedCIDRS corresponds to the "allowed_cidrs" API field.
- `AllowedCIDRSV6` (`[]JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSV6Item`) — tag ``json:"allowed_cidrs_v6,omitempty"``: AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.

#### `type JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSItem` (struct)

```go
type JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSItem represents the JITAuthorizeAccessResponseUserRoleAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSV6Item` (struct)

```go
type JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSV6Item represents the JITAuthorizeAccessResponseUserRoleAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type JITListAccessResponse` (struct)

```go
type JITListAccessResponse struct {
	// Items corresponds to the "items" API field.
	Items []JITListAccessResponseItemsItem `json:"items"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

JITListAccessResponse represents the JitListAccessResponse_Output payload in the Supabase Management API.

**Campos:**

- `Items` (`[]JITListAccessResponseItemsItem`) — tag ``json:"items"``: Items corresponds to the "items" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x JITListAccessResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes JITListAccessResponse merged with any unknown fields preserved in Extra.

```go
func (x *JITListAccessResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes JITListAccessResponse while preserving unknown fields in Extra.

#### `type JITListAccessResponseItemsItem` (struct)

```go
type JITListAccessResponseItemsItem struct {
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt string `json:"expires_at,omitempty"`
	// InviteID corresponds to the "invite_id" API field.
	InviteID string `json:"invite_id,omitempty"`
	// PrimaryEmail corresponds to the "primary_email" API field.
	PrimaryEmail string `json:"primary_email,omitempty"`
	// UserID corresponds to the "user_id" API field.
	UserID json.RawMessage `json:"user_id,omitempty"`
	// UserRoles corresponds to the "user_roles" API field.
	UserRoles []JITListAccessResponseItemsItemUserRolesItem `json:"user_roles,omitempty"`
}
```

JITListAccessResponseItemsItem represents the JITListAccessResponse.itemsItem payload in the Supabase Management API.

**Campos:**

- `ExpiresAt` (`string`) — tag ``json:"expires_at,omitempty"``: ExpiresAt corresponds to the "expires_at" API field.
- `InviteID` (`string`) — tag ``json:"invite_id,omitempty"``: InviteID corresponds to the "invite_id" API field.
- `PrimaryEmail` (`string`) — tag ``json:"primary_email,omitempty"``: PrimaryEmail corresponds to the "primary_email" API field.
- `UserID` (`json.RawMessage`) — tag ``json:"user_id,omitempty"``: UserID corresponds to the "user_id" API field.
- `UserRoles` (`[]JITListAccessResponseItemsItemUserRolesItem`) — tag ``json:"user_roles,omitempty"``: UserRoles corresponds to the "user_roles" API field.

#### `type JITListAccessResponseItemsItemUserRolesItem` (struct)

```go
type JITListAccessResponseItemsItemUserRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *JITListAccessResponseItemsItemUserRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}
```

JITListAccessResponseItemsItemUserRolesItem represents the JITListAccessResponseItemsItem.user_rolesItem payload in the Supabase Management API.

**Campos:**

- `AllowedNetworks` (`*JITListAccessResponseItemsItemUserRolesItemAllowedNetworks`) — tag ``json:"allowed_networks,omitempty"``: AllowedNetworks corresponds to the "allowed_networks" API field.
- `BranchesOnly` (`bool`) — tag ``json:"branches_only,omitempty"``: BranchesOnly corresponds to the "branches_only" API field.
- `ExpiresAt` (`float64`) — tag ``json:"expires_at,omitempty"``: ExpiresAt corresponds to the "expires_at" API field.
- `Role` (`string`) — tag ``json:"role"``: Role corresponds to the "role" API field.

#### `type JITListAccessResponseItemsItemUserRolesItemAllowedNetworks` (struct)

```go
type JITListAccessResponseItemsItemUserRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}
```

JITListAccessResponseItemsItemUserRolesItemAllowedNetworks represents the JITListAccessResponseItemsItemUserRolesItem.allowed_networks payload in the Supabase Management API.

**Campos:**

- `AllowedCIDRS` (`[]JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSItem`) — tag ``json:"allowed_cidrs,omitempty"``: AllowedCIDRS corresponds to the "allowed_cidrs" API field.
- `AllowedCIDRSV6` (`[]JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSV6Item`) — tag ``json:"allowed_cidrs_v6,omitempty"``: AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.

#### `type JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSItem` (struct)

```go
type JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSItem represents the JITListAccessResponseItemsItemUserRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSV6Item` (struct)

```go
type JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSV6Item represents the JITListAccessResponseItemsItemUserRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type JitAccessConfigResponse` (struct)

```go
type JitAccessConfigResponse struct {
	// State is the JIT access state ("enabled", "disabled", or "unavailable").
	State string `json:"state,omitempty"`
	// AppliedSuccessfully reports whether the JIT configuration was applied.
	AppliedSuccessfully *bool `json:"appliedSuccessfully,omitempty"`
	// UnavailableReason explains why JIT access is unavailable when State is "unavailable".
	UnavailableReason string `json:"unavailableReason,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

JitAccessConfigResponse represents the response from GET and PUT
/v1/projects/{ref}/jit-access.

**Campos:**

- `State` (`string`) — tag ``json:"state,omitempty"``: State is the JIT access state ("enabled", "disabled", or "unavailable").
- `AppliedSuccessfully` (`*bool`) — tag ``json:"appliedSuccessfully,omitempty"``: AppliedSuccessfully reports whether the JIT configuration was applied.
- `UnavailableReason` (`string`) — tag ``json:"unavailableReason,omitempty"``: UnavailableReason explains why JIT access is unavailable when State is "unavailable".
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x JitAccessConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes JitAccessConfigResponse merged with any unknown fields in Extra.

```go
func (x *JitAccessConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes JitAccessConfigResponse while preserving unknown fields in Extra.

#### `type LegacyAPIKeysResponse` (struct)

```go
type LegacyAPIKeysResponse struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

LegacyAPIKeysResponse represents the LegacyApiKeysResponse_Output payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x LegacyAPIKeysResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes LegacyAPIKeysResponse merged with any unknown fields preserved in Extra.

```go
func (x *LegacyAPIKeysResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes LegacyAPIKeysResponse while preserving unknown fields in Extra.

#### `type ListEntitlementsResponse` (struct)

```go
type ListEntitlementsResponse struct {
	// Entitlements corresponds to the "entitlements" API field.
	Entitlements []ListEntitlementsResponseEntitlementsItem `json:"entitlements"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ListEntitlementsResponse represents the V1ListEntitlementsResponse_Output payload in the Supabase Management API.

**Campos:**

- `Entitlements` (`[]ListEntitlementsResponseEntitlementsItem`) — tag ``json:"entitlements"``: Entitlements corresponds to the "entitlements" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ListEntitlementsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ListEntitlementsResponse merged with any unknown fields preserved in Extra.

```go
func (x *ListEntitlementsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ListEntitlementsResponse while preserving unknown fields in Extra.

#### `type ListEntitlementsResponseEntitlementsItem` (struct)

```go
type ListEntitlementsResponseEntitlementsItem struct {
	// Config corresponds to the "config" API field.
	Config ListEntitlementsResponseEntitlementsItemConfig `json:"config"`
	// Feature corresponds to the "feature" API field.
	Feature ListEntitlementsResponseEntitlementsItemFeature `json:"feature"`
	// HasAccess corresponds to the "hasAccess" API field.
	HasAccess bool `json:"hasAccess"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

ListEntitlementsResponseEntitlementsItem represents the ListEntitlementsResponse.entitlementsItem payload in the Supabase Management API.

**Campos:**

- `Config` (`ListEntitlementsResponseEntitlementsItemConfig`) — tag ``json:"config"``: Config corresponds to the "config" API field.
- `Feature` (`ListEntitlementsResponseEntitlementsItemFeature`) — tag ``json:"feature"``: Feature corresponds to the "feature" API field.
- `HasAccess` (`bool`) — tag ``json:"hasAccess"``: HasAccess corresponds to the "hasAccess" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type ListEntitlementsResponseEntitlementsItemConfig` (struct)

```go
type ListEntitlementsResponseEntitlementsItemConfig struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled,omitempty"`
	// Unit corresponds to the "unit" API field.
	Unit string `json:"unit,omitempty"`
	// Unlimited corresponds to the "unlimited" API field.
	Unlimited bool `json:"unlimited,omitempty"`
	// Value corresponds to the "value" API field.
	Value float64 `json:"value,omitempty"`
	// Set corresponds to the "set" API field.
	Set []string `json:"set,omitempty"`
}
```

ListEntitlementsResponseEntitlementsItemConfig represents the ListEntitlementsResponseEntitlementsItem.config payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled,omitempty"``: Enabled corresponds to the "enabled" API field.
- `Unit` (`string`) — tag ``json:"unit,omitempty"``: Unit corresponds to the "unit" API field.
- `Unlimited` (`bool`) — tag ``json:"unlimited,omitempty"``: Unlimited corresponds to the "unlimited" API field.
- `Value` (`float64`) — tag ``json:"value,omitempty"``: Value corresponds to the "value" API field.
- `Set` (`[]string`) — tag ``json:"set,omitempty"``: Set corresponds to the "set" API field.

#### `type ListEntitlementsResponseEntitlementsItemFeature` (struct)

```go
type ListEntitlementsResponseEntitlementsItemFeature struct {
	// Key corresponds to the "key" API field.
	Key string `json:"key"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

ListEntitlementsResponseEntitlementsItemFeature represents the ListEntitlementsResponseEntitlementsItem.feature payload in the Supabase Management API.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key corresponds to the "key" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type ListProjectAddonsResponse` (struct)

```go
type ListProjectAddonsResponse struct {
	// AvailableAddons corresponds to the "available_addons" API field.
	AvailableAddons []ListProjectAddonsResponseAvailableAddonsItem `json:"available_addons"`
	// SelectedAddons corresponds to the "selected_addons" API field.
	SelectedAddons []ListProjectAddonsResponseSelectedAddonsItem `json:"selected_addons"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ListProjectAddonsResponse represents the ListProjectAddonsResponse_Output payload in the Supabase Management API.

**Campos:**

- `AvailableAddons` (`[]ListProjectAddonsResponseAvailableAddonsItem`) — tag ``json:"available_addons"``: AvailableAddons corresponds to the "available_addons" API field.
- `SelectedAddons` (`[]ListProjectAddonsResponseSelectedAddonsItem`) — tag ``json:"selected_addons"``: SelectedAddons corresponds to the "selected_addons" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ListProjectAddonsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ListProjectAddonsResponse merged with any unknown fields preserved in Extra.

```go
func (x *ListProjectAddonsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ListProjectAddonsResponse while preserving unknown fields in Extra.

#### `type ListProjectAddonsResponseAvailableAddonsItem` (struct)

```go
type ListProjectAddonsResponseAvailableAddonsItem struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// Variants corresponds to the "variants" API field.
	Variants []ListProjectAddonsResponseAvailableAddonsItemVariantsItem `json:"variants"`
}
```

ListProjectAddonsResponseAvailableAddonsItem represents the ListProjectAddonsResponse.available_addonsItem payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.
- `Variants` (`[]ListProjectAddonsResponseAvailableAddonsItemVariantsItem`) — tag ``json:"variants"``: Variants corresponds to the "variants" API field.

#### `type ListProjectAddonsResponseAvailableAddonsItemVariantsItem` (struct)

```go
type ListProjectAddonsResponseAvailableAddonsItemVariantsItem struct {
	// ID corresponds to the "id" API field.
	ID json.RawMessage `json:"id"`
	// Meta corresponds to the "meta" API field.
	Meta json.RawMessage `json:"meta,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Price corresponds to the "price" API field.
	Price ListProjectAddonsResponseAvailableAddonsItemVariantsItemPrice `json:"price"`
}
```

ListProjectAddonsResponseAvailableAddonsItemVariantsItem represents the ListProjectAddonsResponseAvailableAddonsItem.variantsItem payload in the Supabase Management API.

**Campos:**

- `ID` (`json.RawMessage`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Meta` (`json.RawMessage`) — tag ``json:"meta,omitempty"``: Meta corresponds to the "meta" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Price` (`ListProjectAddonsResponseAvailableAddonsItemVariantsItemPrice`) — tag ``json:"price"``: Price corresponds to the "price" API field.

#### `type ListProjectAddonsResponseAvailableAddonsItemVariantsItemPrice` (struct)

```go
type ListProjectAddonsResponseAvailableAddonsItemVariantsItemPrice struct {
	// Amount corresponds to the "amount" API field.
	Amount float64 `json:"amount"`
	// Description corresponds to the "description" API field.
	Description string `json:"description"`
	// Interval corresponds to the "interval" API field.
	Interval string `json:"interval"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

ListProjectAddonsResponseAvailableAddonsItemVariantsItemPrice represents the ListProjectAddonsResponseAvailableAddonsItemVariantsItem.price payload in the Supabase Management API.

**Campos:**

- `Amount` (`float64`) — tag ``json:"amount"``: Amount corresponds to the "amount" API field.
- `Description` (`string`) — tag ``json:"description"``: Description corresponds to the "description" API field.
- `Interval` (`string`) — tag ``json:"interval"``: Interval corresponds to the "interval" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type ListProjectAddonsResponseSelectedAddonsItem` (struct)

```go
type ListProjectAddonsResponseSelectedAddonsItem struct {
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// Variant corresponds to the "variant" API field.
	Variant ListProjectAddonsResponseSelectedAddonsItemVariant `json:"variant"`
}
```

ListProjectAddonsResponseSelectedAddonsItem represents the ListProjectAddonsResponse.selected_addonsItem payload in the Supabase Management API.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.
- `Variant` (`ListProjectAddonsResponseSelectedAddonsItemVariant`) — tag ``json:"variant"``: Variant corresponds to the "variant" API field.

#### `type ListProjectAddonsResponseSelectedAddonsItemVariant` (struct)

```go
type ListProjectAddonsResponseSelectedAddonsItemVariant struct {
	// ID corresponds to the "id" API field.
	ID json.RawMessage `json:"id"`
	// Meta corresponds to the "meta" API field.
	Meta json.RawMessage `json:"meta,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Price corresponds to the "price" API field.
	Price ListProjectAddonsResponseSelectedAddonsItemVariantPrice `json:"price"`
}
```

ListProjectAddonsResponseSelectedAddonsItemVariant represents the ListProjectAddonsResponseSelectedAddonsItem.variant payload in the Supabase Management API.

**Campos:**

- `ID` (`json.RawMessage`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Meta` (`json.RawMessage`) — tag ``json:"meta,omitempty"``: Meta corresponds to the "meta" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Price` (`ListProjectAddonsResponseSelectedAddonsItemVariantPrice`) — tag ``json:"price"``: Price corresponds to the "price" API field.

#### `type ListProjectAddonsResponseSelectedAddonsItemVariantPrice` (struct)

```go
type ListProjectAddonsResponseSelectedAddonsItemVariantPrice struct {
	// Amount corresponds to the "amount" API field.
	Amount float64 `json:"amount"`
	// Description corresponds to the "description" API field.
	Description string `json:"description"`
	// Interval corresponds to the "interval" API field.
	Interval string `json:"interval"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

ListProjectAddonsResponseSelectedAddonsItemVariantPrice represents the ListProjectAddonsResponseSelectedAddonsItemVariant.price payload in the Supabase Management API.

**Campos:**

- `Amount` (`float64`) — tag ``json:"amount"``: Amount corresponds to the "amount" API field.
- `Description` (`string`) — tag ``json:"description"``: Description corresponds to the "description" API field.
- `Interval` (`string`) — tag ``json:"interval"``: Interval corresponds to the "interval" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type ListProvidersResponse` (struct)

```go
type ListProvidersResponse struct {
	// Items corresponds to the "items" API field.
	Items []ListProvidersResponseItemsItem `json:"items"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ListProvidersResponse represents the ListProvidersResponse_Output payload in the Supabase Management API.

**Campos:**

- `Items` (`[]ListProvidersResponseItemsItem`) — tag ``json:"items"``: Items corresponds to the "items" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ListProvidersResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ListProvidersResponse merged with any unknown fields preserved in Extra.

```go
func (x *ListProvidersResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ListProvidersResponse while preserving unknown fields in Extra.

#### `type ListProvidersResponseItemsItem` (struct)

```go
type ListProvidersResponseItemsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []ListProvidersResponseItemsItemDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *ListProvidersResponseItemsItemSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}
```

ListProvidersResponseItemsItem represents the ListProvidersResponse.itemsItem payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domains` (`[]ListProvidersResponseItemsItemDomainsItem`) — tag ``json:"domains,omitempty"``: Domains corresponds to the "domains" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `SAML` (`*ListProvidersResponseItemsItemSAML`) — tag ``json:"saml,omitempty"``: SAML corresponds to the "saml" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.

#### `type ListProvidersResponseItemsItemDomainsItem` (struct)

```go
type ListProvidersResponseItemsItemDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}
```

ListProvidersResponseItemsItemDomainsItem represents the ListProvidersResponseItemsItem.domainsItem payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domain` (`string`) — tag ``json:"domain,omitempty"``: Domain corresponds to the "domain" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.

#### `type ListProvidersResponseItemsItemSAML` (struct)

```go
type ListProvidersResponseItemsItemSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *ListProvidersResponseItemsItemSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope corresponds to the "dedicated_scope" API field.
	DedicatedScope bool `json:"dedicated_scope,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}
```

ListProvidersResponseItemsItemSAML represents the ListProvidersResponseItemsItem.saml payload in the Supabase Management API.

**Campos:**

- `AttributeMapping` (`*ListProvidersResponseItemsItemSAMLAttributeMapping`) — tag ``json:"attribute_mapping,omitempty"``: AttributeMapping corresponds to the "attribute_mapping" API field.
- `DedicatedScope` (`bool`) — tag ``json:"dedicated_scope,omitempty"``: DedicatedScope corresponds to the "dedicated_scope" API field.
- `EntityID` (`string`) — tag ``json:"entity_id"``: EntityID corresponds to the "entity_id" API field.
- `MetadataURL` (`string`) — tag ``json:"metadata_url,omitempty"``: MetadataURL corresponds to the "metadata_url" API field.
- `MetadataXML` (`string`) — tag ``json:"metadata_xml,omitempty"``: MetadataXML corresponds to the "metadata_xml" API field.
- `NameIDFormat` (`string`) — tag ``json:"name_id_format,omitempty"``: NameIDFormat corresponds to the "name_id_format" API field.

#### `type ListProvidersResponseItemsItemSAMLAttributeMapping` (struct)

```go
type ListProvidersResponseItemsItemSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]ListProvidersResponseItemsItemSAMLAttributeMappingKeysValue `json:"keys"`
}
```

ListProvidersResponseItemsItemSAMLAttributeMapping represents the ListProvidersResponseItemsItemSAML.attribute_mapping payload in the Supabase Management API.

**Campos:**

- `Keys` (`map[string]ListProvidersResponseItemsItemSAMLAttributeMappingKeysValue`) — tag ``json:"keys"``: Keys corresponds to the "keys" API field.

#### `type ListProvidersResponseItemsItemSAMLAttributeMappingKeysValue` (struct)

```go
type ListProvidersResponseItemsItemSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}
```

ListProvidersResponseItemsItemSAMLAttributeMappingKeysValue represents the ListProvidersResponseItemsItemSAMLAttributeMapping.keysValue payload in the Supabase Management API.

**Campos:**

- `Array` (`bool`) — tag ``json:"array,omitempty"``: Array corresponds to the "array" API field.
- `Default` (`json.RawMessage`) — tag ``json:"default,omitempty"``: Default corresponds to the "default" API field.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Names` (`[]string`) — tag ``json:"names,omitempty"``: Names corresponds to the "names" API field.

#### `type ManagementClient` (struct)

```go
type ManagementClient struct {
	// Profile provides user profile operations.
	Profile *ProfileService
	// Organizations provides organization management operations.
	Organizations *OrganizationsService
	// Projects provides project lifecycle, network, disk, and upgrade operations.
	Projects *ProjectsService
	// Database provides SQL queries, migrations, backups, Postgres/pooler config,
	// JIT access, read replicas, SSL enforcement, and snippets operations.
	Database *DatabaseService
	// Secrets provides project secrets, API keys, and pgsodium operations.
	Secrets *SecretsService
	// Functions provides Edge Functions management and deployment operations.
	Functions *EdgeFunctionsService
	// Branches provides preview branching and branch action operations.
	Branches *BranchesService
	// Auth provides Auth service configuration, signing keys, SSO, and TPA operations.
	Auth *AuthConfigService
	// Analytics provides logs, usage counts, and metrics operations.
	Analytics *AnalyticsService
	// Domains provides custom hostname and vanity subdomain operations.
	Domains *DomainsService
	// OAuth provides OAuth 2.0 authorization, token exchange, and revocation operations.
	OAuth *OAuthService
	// PostgREST provides PostgREST service configuration operations.
	PostgREST *PostgRESTService
	// Storage provides Storage bucket listing and configuration operations.
	Storage *StorageConfigService
	// Realtime provides Realtime configuration and shutdown operations.
	Realtime *RealtimeConfigService
	// Billing provides project billing add-on operations.
	Billing *BillingService
	// Advisors provides performance and security advisor lints.
	Advisors *AdvisorsService

	// tr is the isolated HTTP transport for the Management API.
	tr *transport
}
```

ManagementClient is a safe-for-concurrent-use client for the Supabase
Management API (https://api.supabase.com/v1). It authenticates exclusively
with account-level credentials (Personal Access Token or OAuth 2.0 Bearer
token) and never accepts project API keys.

The Management API is available only on Supabase Cloud; self-hosted
deployments do not expose api.supabase.com/v1.

**Campos:**

- `Profile` (`*ProfileService`): Profile provides user profile operations.
- `Organizations` (`*OrganizationsService`): Organizations provides organization management operations.
- `Projects` (`*ProjectsService`): Projects provides project lifecycle, network, disk, and upgrade operations.
- `Database` (`*DatabaseService`): Database provides SQL queries, migrations, backups, Postgres/pooler config,
- `Secrets` (`*SecretsService`): Secrets provides project secrets, API keys, and pgsodium operations.
- `Functions` (`*EdgeFunctionsService`): Functions provides Edge Functions management and deployment operations.
- `Branches` (`*BranchesService`): Branches provides preview branching and branch action operations.
- `Auth` (`*AuthConfigService`): Auth provides Auth service configuration, signing keys, SSO, and TPA operations.
- `Analytics` (`*AnalyticsService`): Analytics provides logs, usage counts, and metrics operations.
- `Domains` (`*DomainsService`): Domains provides custom hostname and vanity subdomain operations.
- `OAuth` (`*OAuthService`): OAuth provides OAuth 2.0 authorization, token exchange, and revocation operations.
- `PostgREST` (`*PostgRESTService`): PostgREST provides PostgREST service configuration operations.
- `Storage` (`*StorageConfigService`): Storage provides Storage bucket listing and configuration operations.
- `Realtime` (`*RealtimeConfigService`): Realtime provides Realtime configuration and shutdown operations.
- `Billing` (`*BillingService`): Billing provides project billing add-on operations.
- `Advisors` (`*AdvisorsService`): Advisors provides performance and security advisor lints.

**Construtores:**

```go
func NewManagementClient(opts ...ManagementOption) (*ManagementClient, error)
```

- **Parâmetros:** `opts ...ManagementOption`
- **Retornos:** `*ManagementClient`, `error`

NewManagementClient constructs a new [ManagementClient] configured with opts.
The default base URL is https://api.supabase.com. It never mutates any
[*http.Client] supplied via [WithHTTPClient] and never uses
[http.DefaultClient].

```go
func NewManagementClientFromEnv(opts ...ManagementOption) (*ManagementClient, error)
```

- **Parâmetros:** `opts ...ManagementOption`
- **Retornos:** `*ManagementClient`, `error`

NewManagementClientFromEnv constructs a [ManagementClient] from
SUPABASE_ACCESS_TOKEN, SUPABASE_MANAGEMENT_BASE_URL, and SUPABASE_TIMEOUT.
Explicit options in opts take precedence over environment variables. It
returns [ErrMissingCredentials] when no authentication is configured.

#### `type ManagementOption` (interface)

```go
type ManagementOption interface {
	// applyManagement applies the option to cfg.
	applyManagement(cfg *clientConfig) error
}
```

ManagementOption configures a [ManagementClient] created by
[NewManagementClient] or [NewManagementClientFromEnv].

**Construtores:**

```go
func WithAccessToken(token Secret) ManagementOption
```

- **Parâmetros:** `token Secret`
- **Retornos:** `ManagementOption`

WithAccessToken configures a [ManagementClient] to authenticate with a
Supabase Personal Access Token (PAT, typically prefixed with sbp_) or an
OAuth 2.0 access token sent in the Authorization: Bearer header.

Project API keys (sb_secret_, sb_publishable_) are rejected to prevent
credential mix-ups between the Management API and project Data APIs.

```go
func WithAuth(auth Authenticator) ManagementOption
```

- **Parâmetros:** `auth Authenticator`
- **Retornos:** `ManagementOption`

WithAuth configures a [ManagementClient] with a custom [Authenticator]
(for example, [TokenAuth] wrapping an OAuth 2.0 [TokenSource]).

#### `type Migration` (struct)

```go
type Migration struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Version corresponds to the "version" API field.
	Version string `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

Migration represents the V1ListMigrationsResponse_Output payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Version` (`string`) — tag ``json:"version"``: Version corresponds to the "version" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x Migration) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes Migration merged with any unknown fields preserved in Extra.

```go
func (x *Migration) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes Migration while preserving unknown fields in Extra.

#### `type MultipartFile` (struct)

```go
type MultipartFile struct {
	// FieldName is the form field name (for example, "file").
	FieldName string
	// Filename is the filename sent in Content-Disposition. Must not be empty
	// or contain ASCII control characters.
	Filename string
	// ContentType is the optional MIME media type (defaults to
	// "application/octet-stream"). Must be a valid media type without control
	// characters.
	ContentType string
	// Reader streams the file bytes. Callers remain responsible for closing any
	// [io.Closer] reader and must not reuse a reader after context cancellation.
	Reader io.Reader
}
```

MultipartFile describes a file streamed in a multipart/form-data upload such
as [EdgeFunctionsService.Deploy].

**Campos:**

- `FieldName` (`string`): FieldName is the form field name (for example, "file").
- `Filename` (`string`): Filename is the filename sent in Content-Disposition. Must not be empty
- `ContentType` (`string`): ContentType is the optional MIME media type (defaults to
- `Reader` (`io.Reader`): Reader streams the file bytes. Callers remain responsible for closing any

#### `type NetworkBanResponse` (struct)

```go
type NetworkBanResponse struct {
	// BannedIpv4Addresses corresponds to the "banned_ipv4_addresses" API field.
	BannedIpv4Addresses []string `json:"banned_ipv4_addresses"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NetworkBanResponse represents the NetworkBanResponse_Output payload in the Supabase Management API.

**Campos:**

- `BannedIpv4Addresses` (`[]string`) — tag ``json:"banned_ipv4_addresses"``: BannedIpv4Addresses corresponds to the "banned_ipv4_addresses" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x NetworkBanResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes NetworkBanResponse merged with any unknown fields preserved in Extra.

```go
func (x *NetworkBanResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes NetworkBanResponse while preserving unknown fields in Extra.

#### `type NetworkBanResponseEnriched` (struct)

```go
type NetworkBanResponseEnriched struct {
	// BannedIpv4Addresses corresponds to the "banned_ipv4_addresses" API field.
	BannedIpv4Addresses []NetworkBanResponseEnrichedBannedIpv4AddressesItem `json:"banned_ipv4_addresses"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NetworkBanResponseEnriched represents the NetworkBanResponseEnriched_Output payload in the Supabase Management API.

**Campos:**

- `BannedIpv4Addresses` (`[]NetworkBanResponseEnrichedBannedIpv4AddressesItem`) — tag ``json:"banned_ipv4_addresses"``: BannedIpv4Addresses corresponds to the "banned_ipv4_addresses" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x NetworkBanResponseEnriched) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes NetworkBanResponseEnriched merged with any unknown fields preserved in Extra.

```go
func (x *NetworkBanResponseEnriched) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes NetworkBanResponseEnriched while preserving unknown fields in Extra.

#### `type NetworkBanResponseEnrichedBannedIpv4AddressesItem` (struct)

```go
type NetworkBanResponseEnrichedBannedIpv4AddressesItem struct {
	// BannedAddress corresponds to the "banned_address" API field.
	BannedAddress string `json:"banned_address"`
	// Identifier corresponds to the "identifier" API field.
	Identifier string `json:"identifier"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

NetworkBanResponseEnrichedBannedIpv4AddressesItem represents the NetworkBanResponseEnriched.banned_ipv4_addressesItem payload in the Supabase Management API.

**Campos:**

- `BannedAddress` (`string`) — tag ``json:"banned_address"``: BannedAddress corresponds to the "banned_address" API field.
- `Identifier` (`string`) — tag ``json:"identifier"``: Identifier corresponds to the "identifier" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type NetworkRestrictionsPatchRequest` (struct)

```go
type NetworkRestrictionsPatchRequest struct {
	// Add corresponds to the "add" API field.
	Add *NetworkRestrictionsPatchRequestAdd `json:"add,omitempty"`
	// Remove corresponds to the "remove" API field.
	Remove *NetworkRestrictionsPatchRequestRemove `json:"remove,omitempty"`
}
```

NetworkRestrictionsPatchRequest represents the NetworkRestrictionsPatchRequest payload in the Supabase Management API.

**Campos:**

- `Add` (`*NetworkRestrictionsPatchRequestAdd`) — tag ``json:"add,omitempty"``: Add corresponds to the "add" API field.
- `Remove` (`*NetworkRestrictionsPatchRequestRemove`) — tag ``json:"remove,omitempty"``: Remove corresponds to the "remove" API field.

#### `type NetworkRestrictionsPatchRequestAdd` (struct)

```go
type NetworkRestrictionsPatchRequestAdd struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}
```

NetworkRestrictionsPatchRequestAdd represents the NetworkRestrictionsPatchRequest.add payload in the Supabase Management API.

**Campos:**

- `DBAllowedCIDRS` (`[]string`) — tag ``json:"dbAllowedCidrs,omitempty"``: DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
- `DBAllowedCIDRSV6` (`[]string`) — tag ``json:"dbAllowedCidrsV6,omitempty"``: DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.

#### `type NetworkRestrictionsPatchRequestRemove` (struct)

```go
type NetworkRestrictionsPatchRequestRemove struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}
```

NetworkRestrictionsPatchRequestRemove represents the NetworkRestrictionsPatchRequest.remove payload in the Supabase Management API.

**Campos:**

- `DBAllowedCIDRS` (`[]string`) — tag ``json:"dbAllowedCidrs,omitempty"``: DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
- `DBAllowedCIDRSV6` (`[]string`) — tag ``json:"dbAllowedCidrsV6,omitempty"``: DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.

#### `type NetworkRestrictionsRequest` (struct)

```go
type NetworkRestrictionsRequest struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}
```

NetworkRestrictionsRequest represents the NetworkRestrictionsRequest payload in the Supabase Management API.

**Campos:**

- `DBAllowedCIDRS` (`[]string`) — tag ``json:"dbAllowedCidrs,omitempty"``: DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
- `DBAllowedCIDRSV6` (`[]string`) — tag ``json:"dbAllowedCidrsV6,omitempty"``: DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.

#### `type NetworkRestrictionsResponse` (struct)

```go
type NetworkRestrictionsResponse struct {
	// AppliedAt corresponds to the "applied_at" API field.
	AppliedAt string `json:"applied_at,omitempty"`
	// Config is at any given point in time, this is the config that the user has requested be applied to their project. The `status` field indicates if it has been applied to the project, or is pending. When an updated config is received, the applied config is moved to `old_config`.
	Config NetworkRestrictionsResponseConfig `json:"config"`
	// Entitlement corresponds to the "entitlement" API field.
	Entitlement string `json:"entitlement"`
	// OldConfig is populated when a new config has been received, but not registered as successfully applied to a project.
	OldConfig *NetworkRestrictionsResponseOldConfig `json:"old_config,omitempty"`
	// PendingConfig is present when a change that was never applied is waiting for review. `config` is the list the project enforces. Apply or reject the change with `POST /v1/projects/{ref}/network-restrictions/review`; submitting a new config also replaces it.
	PendingConfig *NetworkRestrictionsResponsePendingConfig `json:"pending_config,omitempty"`
	// PendingRequestedAt is when the change in `pending_config` was requested. Send it as `requested_at` to the review endpoint.
	PendingRequestedAt string `json:"pending_requested_at,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NetworkRestrictionsResponse represents the NetworkRestrictionsResponse_Output payload in the Supabase Management API.

**Campos:**

- `AppliedAt` (`string`) — tag ``json:"applied_at,omitempty"``: AppliedAt corresponds to the "applied_at" API field.
- `Config` (`NetworkRestrictionsResponseConfig`) — tag ``json:"config"``: Config is at any given point in time, this is the config that the user has requested be applied to their project. The `status` field indicates if it has been applied to the project, or is pending. When an updated config is received, the applied config is moved to `old_config`.
- `Entitlement` (`string`) — tag ``json:"entitlement"``: Entitlement corresponds to the "entitlement" API field.
- `OldConfig` (`*NetworkRestrictionsResponseOldConfig`) — tag ``json:"old_config,omitempty"``: OldConfig is populated when a new config has been received, but not registered as successfully applied to a project.
- `PendingConfig` (`*NetworkRestrictionsResponsePendingConfig`) — tag ``json:"pending_config,omitempty"``: PendingConfig is present when a change that was never applied is waiting for review. `config` is the list the project enforces. Apply or reject the change with `POST /v1/projects/{ref}/network-restrictions/review`; submitting a new config also replaces it.
- `PendingRequestedAt` (`string`) — tag ``json:"pending_requested_at,omitempty"``: PendingRequestedAt is when the change in `pending_config` was requested. Send it as `requested_at` to the review endpoint.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x NetworkRestrictionsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes NetworkRestrictionsResponse merged with any unknown fields preserved in Extra.

```go
func (x *NetworkRestrictionsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes NetworkRestrictionsResponse while preserving unknown fields in Extra.

#### `type NetworkRestrictionsResponseConfig` (struct)

```go
type NetworkRestrictionsResponseConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}
```

NetworkRestrictionsResponseConfig represents the NetworkRestrictionsResponse.config payload in the Supabase Management API.

**Campos:**

- `DBAllowedCIDRS` (`[]string`) — tag ``json:"dbAllowedCidrs,omitempty"``: DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
- `DBAllowedCIDRSV6` (`[]string`) — tag ``json:"dbAllowedCidrsV6,omitempty"``: DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.

#### `type NetworkRestrictionsResponseOldConfig` (struct)

```go
type NetworkRestrictionsResponseOldConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}
```

NetworkRestrictionsResponseOldConfig represents the NetworkRestrictionsResponse.old_config payload in the Supabase Management API.

**Campos:**

- `DBAllowedCIDRS` (`[]string`) — tag ``json:"dbAllowedCidrs,omitempty"``: DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
- `DBAllowedCIDRSV6` (`[]string`) — tag ``json:"dbAllowedCidrsV6,omitempty"``: DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.

#### `type NetworkRestrictionsResponsePendingConfig` (struct)

```go
type NetworkRestrictionsResponsePendingConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}
```

NetworkRestrictionsResponsePendingConfig represents the NetworkRestrictionsResponse.pending_config payload in the Supabase Management API.

**Campos:**

- `DBAllowedCIDRS` (`[]string`) — tag ``json:"dbAllowedCidrs,omitempty"``: DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
- `DBAllowedCIDRSV6` (`[]string`) — tag ``json:"dbAllowedCidrsV6,omitempty"``: DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.

#### `type NetworkRestrictionsReviewRequest` (struct)

```go
type NetworkRestrictionsReviewRequest struct {
	// Action is `apply` replaces the enforced list with the pending one and applies it. `reject` discards the pending one and keeps the enforced list.
	Action string `json:"action"`
	// RequestedAt is the `pending_requested_at` of the change being reviewed. Only that change is resolved: if another one has replaced it, the request gets a 409.
	RequestedAt string `json:"requested_at"`
}
```

NetworkRestrictionsReviewRequest represents the NetworkRestrictionsReviewRequest payload in the Supabase Management API.

**Campos:**

- `Action` (`string`) — tag ``json:"action"``: Action is `apply` replaces the enforced list with the pending one and applies it. `reject` discards the pending one and keeps the enforced list.
- `RequestedAt` (`string`) — tag ``json:"requested_at"``: RequestedAt is the `pending_requested_at` of the change being reviewed. Only that change is resolved: if another one has replaced it, the request gets a 409.

#### `type NetworkRestrictionsV2Response` (struct)

```go
type NetworkRestrictionsV2Response struct {
	// AppliedAt corresponds to the "applied_at" API field.
	AppliedAt string `json:"applied_at,omitempty"`
	// Config is at any given point in time, this is the config that the user has requested be applied to their project. The `status` field indicates if it has been applied to the project, or is pending. When an updated config is received, the applied config is moved to `old_config`.
	Config NetworkRestrictionsV2ResponseConfig `json:"config"`
	// Entitlement corresponds to the "entitlement" API field.
	Entitlement string `json:"entitlement"`
	// OldConfig is populated when a new config has been received, but not registered as successfully applied to a project.
	OldConfig *NetworkRestrictionsV2ResponseOldConfig `json:"old_config,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

NetworkRestrictionsV2Response represents the NetworkRestrictionsV2Response_Output payload in the Supabase Management API.

**Campos:**

- `AppliedAt` (`string`) — tag ``json:"applied_at,omitempty"``: AppliedAt corresponds to the "applied_at" API field.
- `Config` (`NetworkRestrictionsV2ResponseConfig`) — tag ``json:"config"``: Config is at any given point in time, this is the config that the user has requested be applied to their project. The `status` field indicates if it has been applied to the project, or is pending. When an updated config is received, the applied config is moved to `old_config`.
- `Entitlement` (`string`) — tag ``json:"entitlement"``: Entitlement corresponds to the "entitlement" API field.
- `OldConfig` (`*NetworkRestrictionsV2ResponseOldConfig`) — tag ``json:"old_config,omitempty"``: OldConfig is populated when a new config has been received, but not registered as successfully applied to a project.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x NetworkRestrictionsV2Response) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes NetworkRestrictionsV2Response merged with any unknown fields preserved in Extra.

```go
func (x *NetworkRestrictionsV2Response) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes NetworkRestrictionsV2Response while preserving unknown fields in Extra.

#### `type NetworkRestrictionsV2ResponseConfig` (struct)

```go
type NetworkRestrictionsV2ResponseConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []NetworkRestrictionsV2ResponseConfigDBAllowedCIDRSItem `json:"dbAllowedCidrs,omitempty"`
}
```

NetworkRestrictionsV2ResponseConfig represents the NetworkRestrictionsV2Response.config payload in the Supabase Management API.

**Campos:**

- `DBAllowedCIDRS` (`[]NetworkRestrictionsV2ResponseConfigDBAllowedCIDRSItem`) — tag ``json:"dbAllowedCidrs,omitempty"``: DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.

#### `type NetworkRestrictionsV2ResponseConfigDBAllowedCIDRSItem` (struct)

```go
type NetworkRestrictionsV2ResponseConfigDBAllowedCIDRSItem struct {
	// Address corresponds to the "address" API field.
	Address string `json:"address"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

NetworkRestrictionsV2ResponseConfigDBAllowedCIDRSItem represents the NetworkRestrictionsV2ResponseConfig.dbAllowedCidrsItem payload in the Supabase Management API.

**Campos:**

- `Address` (`string`) — tag ``json:"address"``: Address corresponds to the "address" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type NetworkRestrictionsV2ResponseOldConfig` (struct)

```go
type NetworkRestrictionsV2ResponseOldConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []NetworkRestrictionsV2ResponseOldConfigDBAllowedCIDRSItem `json:"dbAllowedCidrs,omitempty"`
}
```

NetworkRestrictionsV2ResponseOldConfig represents the NetworkRestrictionsV2Response.old_config payload in the Supabase Management API.

**Campos:**

- `DBAllowedCIDRS` (`[]NetworkRestrictionsV2ResponseOldConfigDBAllowedCIDRSItem`) — tag ``json:"dbAllowedCidrs,omitempty"``: DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.

#### `type NetworkRestrictionsV2ResponseOldConfigDBAllowedCIDRSItem` (struct)

```go
type NetworkRestrictionsV2ResponseOldConfigDBAllowedCIDRSItem struct {
	// Address corresponds to the "address" API field.
	Address string `json:"address"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

NetworkRestrictionsV2ResponseOldConfigDBAllowedCIDRSItem represents the NetworkRestrictionsV2ResponseOldConfig.dbAllowedCidrsItem payload in the Supabase Management API.

**Campos:**

- `Address` (`string`) — tag ``json:"address"``: Address corresponds to the "address" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type Nullable` (struct)

```go
type Nullable[T any] struct {
	// set reports whether the field was explicitly assigned (value or null).
	set bool
	// null reports whether the field was explicitly set to JSON null.
	null bool
	// value holds the underlying value when set is true and null is false.
	value T
}
```

Nullable represents an optional JSON field with three distinct states:
unset (omitted from JSON when tagged with omitzero), explicitly null, or
holding a value of type T.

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

Some returns a [Nullable] holding v.

**Métodos:**

```go
func (n Nullable[T]) IsNull() bool
```

- **Retornos:** `bool`

IsNull reports whether n was explicitly assigned JSON null.

```go
func (n Nullable[T]) IsSet() bool
```

- **Retornos:** `bool`

IsSet reports whether n was explicitly assigned a value or null.

```go
func (n Nullable[T]) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether n is unset. Struct fields of type [Nullable] should
use json:"...,omitzero" so unset fields are omitted.

```go
func (n Nullable[T]) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes n as JSON null when null or unset, or marshals the
underlying value otherwise.

```go
func (n *Nullable[T]) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes a JSON value or null into n.

```go
func (n Nullable[T]) Value() (T, bool)
```

- **Retornos:** `T`, `bool`

Value returns the underlying value and true when n holds a non-null value.

#### `type OAUTHRevokeTokenBody` (struct)

```go
type OAUTHRevokeTokenBody struct {
	// ClientID corresponds to the "client_id" API field.
	ClientID string `json:"client_id"`
	// ClientSecret corresponds to the "client_secret" API field.
	ClientSecret Secret `json:"client_secret"`
	// RefreshToken corresponds to the "refresh_token" API field.
	RefreshToken Secret `json:"refresh_token"`
}
```

OAUTHRevokeTokenBody represents the OAuthRevokeTokenBody payload in the Supabase Management API.

**Campos:**

- `ClientID` (`string`) — tag ``json:"client_id"``: ClientID corresponds to the "client_id" API field.
- `ClientSecret` (`Secret`) — tag ``json:"client_secret"``: ClientSecret corresponds to the "client_secret" API field.
- `RefreshToken` (`Secret`) — tag ``json:"refresh_token"``: RefreshToken corresponds to the "refresh_token" API field.

#### `type OAUTHTokenBody` (struct)

```go
type OAUTHTokenBody struct {
	// Assertion is iDJAG assertion JWT for grant_type=urn:ietf:params:oauth:grant-type:jwt-bearer. Beta - available on Team and Enterprise plans only.
	Assertion *string `json:"assertion,omitempty"`
	// ClientID corresponds to the "client_id" API field.
	ClientID *string `json:"client_id,omitempty"`
	// ClientSecret corresponds to the "client_secret" API field.
	ClientSecret Secret `json:"client_secret,omitzero"`
	// Code corresponds to the "code" API field.
	Code *string `json:"code,omitempty"`
	// CodeVerifier corresponds to the "code_verifier" API field.
	CodeVerifier Secret `json:"code_verifier,omitzero"`
	// GrantType corresponds to the "grant_type" API field.
	GrantType *string `json:"grant_type,omitempty"`
	// RedirectURI corresponds to the "redirect_uri" API field.
	RedirectURI *string `json:"redirect_uri,omitempty"`
	// RefreshToken corresponds to the "refresh_token" API field.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// Resource is resource indicator for MCP (Model Context Protocol) clients.
	Resource *string `json:"resource,omitempty"`
	// Scope corresponds to the "scope" API field.
	Scope *string `json:"scope,omitempty"`
}
```

OAUTHTokenBody represents the OAuthTokenBody payload in the Supabase Management API.

**Campos:**

- `Assertion` (`*string`) — tag ``json:"assertion,omitempty"``: Assertion is iDJAG assertion JWT for grant_type=urn:ietf:params:oauth:grant-type:jwt-bearer. Beta - available on Team and Enterprise plans only.
- `ClientID` (`*string`) — tag ``json:"client_id,omitempty"``: ClientID corresponds to the "client_id" API field.
- `ClientSecret` (`Secret`) — tag ``json:"client_secret,omitzero"``: ClientSecret corresponds to the "client_secret" API field.
- `Code` (`*string`) — tag ``json:"code,omitempty"``: Code corresponds to the "code" API field.
- `CodeVerifier` (`Secret`) — tag ``json:"code_verifier,omitzero"``: CodeVerifier corresponds to the "code_verifier" API field.
- `GrantType` (`*string`) — tag ``json:"grant_type,omitempty"``: GrantType corresponds to the "grant_type" API field.
- `RedirectURI` (`*string`) — tag ``json:"redirect_uri,omitempty"``: RedirectURI corresponds to the "redirect_uri" API field.
- `RefreshToken` (`Secret`) — tag ``json:"refresh_token,omitzero"``: RefreshToken corresponds to the "refresh_token" API field.
- `Resource` (`*string`) — tag ``json:"resource,omitempty"``: Resource is resource indicator for MCP (Model Context Protocol) clients.
- `Scope` (`*string`) — tag ``json:"scope,omitempty"``: Scope corresponds to the "scope" API field.

#### `type OAUTHTokenResponse` (struct)

```go
type OAUTHTokenResponse struct {
	// AccessToken corresponds to the "access_token" API field.
	AccessToken Secret `json:"access_token"`
	// ExpiresIn corresponds to the "expires_in" API field.
	ExpiresIn int64 `json:"expires_in"`
	// ProjectRefs is project refs the token is limited to. `null` means all projects.
	ProjectRefs []string `json:"project_refs,omitempty"`
	// RefreshToken is the `urn:ietf:params:oauth:grant-type:jwt-bearer` grant type issues access tokens only, no refresh token is returned and the token cannot be revoked via `/v1/oauth/revoke`.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// Scope is space-delimited scopes granted to the token. Omitted when no scopes were granted.
	Scope string `json:"scope,omitempty"`
	// TokenType corresponds to the "token_type" API field.
	TokenType string `json:"token_type"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

OAUTHTokenResponse represents the OAuthTokenResponse_Output payload in the Supabase Management API.

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"access_token"``: AccessToken corresponds to the "access_token" API field.
- `ExpiresIn` (`int64`) — tag ``json:"expires_in"``: ExpiresIn corresponds to the "expires_in" API field.
- `ProjectRefs` (`[]string`) — tag ``json:"project_refs,omitempty"``: ProjectRefs is project refs the token is limited to. `null` means all projects.
- `RefreshToken` (`Secret`) — tag ``json:"refresh_token,omitzero"``: RefreshToken is the `urn:ietf:params:oauth:grant-type:jwt-bearer` grant type issues access tokens only, no refresh token is returned and the token cannot be revoked via `/v1/oauth/revoke`.
- `Scope` (`string`) — tag ``json:"scope,omitempty"``: Scope is space-delimited scopes granted to the token. Omitted when no scopes were granted.
- `TokenType` (`string`) — tag ``json:"token_type"``: TokenType corresponds to the "token_type" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x OAUTHTokenResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes OAUTHTokenResponse merged with any unknown fields preserved in Extra.

```go
func (x *OAUTHTokenResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes OAUTHTokenResponse while preserving unknown fields in Extra.

#### `type OAuthAuthorizeParams` (struct)

```go
type OAuthAuthorizeParams struct {
	// ClientID sets the "client_id" query parameter.
	ClientID string
	// ResponseType sets the "response_type" query parameter.
	ResponseType string
	// RedirectURI sets the "redirect_uri" query parameter.
	RedirectURI string
	// Scope sets the "scope" query parameter.
	Scope string
	// State sets the "state" query parameter.
	State string
	// ResponseMode sets the "response_mode" query parameter.
	ResponseMode string
	// CodeChallenge sets the "code_challenge" query parameter.
	CodeChallenge string
	// CodeChallengeMethod sets the "code_challenge_method" query parameter.
	CodeChallengeMethod string
	// OrganizationSlug sets the "organization_slug" query parameter: Organization slug.
	OrganizationSlug string
	// ProjectRef sets the "project_ref" query parameter: Project ref.
	ProjectRef string
	// TargetFlow sets the "target_flow" query parameter: Partner sign-in hint sent by ChatGPT.
	TargetFlow string
	// IdpHint sets the "idp_hint" query parameter: Partner sign-in hint sent by Claude.
	IdpHint string
	// Resource indicator for MCP (Model Context Protocol) clients.
	Resource string
}
```

OAuthAuthorizeParams holds query parameters for [OAuthService.Authorize].

**Campos:**

- `ClientID` (`string`): ClientID sets the "client_id" query parameter.
- `ResponseType` (`string`): ResponseType sets the "response_type" query parameter.
- `RedirectURI` (`string`): RedirectURI sets the "redirect_uri" query parameter.
- `Scope` (`string`): Scope sets the "scope" query parameter.
- `State` (`string`): State sets the "state" query parameter.
- `ResponseMode` (`string`): ResponseMode sets the "response_mode" query parameter.
- `CodeChallenge` (`string`): CodeChallenge sets the "code_challenge" query parameter.
- `CodeChallengeMethod` (`string`): CodeChallengeMethod sets the "code_challenge_method" query parameter.
- `OrganizationSlug` (`string`): OrganizationSlug sets the "organization_slug" query parameter: Organization slug.
- `ProjectRef` (`string`): ProjectRef sets the "project_ref" query parameter: Project ref.
- `TargetFlow` (`string`): TargetFlow sets the "target_flow" query parameter: Partner sign-in hint sent by ChatGPT.
- `IdpHint` (`string`): IdpHint sets the "idp_hint" query parameter: Partner sign-in hint sent by Claude.
- `Resource` (`string`): Resource indicator for MCP (Model Context Protocol) clients.

#### `type OAuthAuthorizeProjectClaimParams` (struct)

```go
type OAuthAuthorizeProjectClaimParams struct {
	// ProjectRef sets the "project_ref" query parameter: Project ref.
	ProjectRef string
	// ClientID sets the "client_id" query parameter.
	ClientID string
	// ResponseType sets the "response_type" query parameter.
	ResponseType string
	// RedirectURI sets the "redirect_uri" query parameter.
	RedirectURI string
	// State sets the "state" query parameter.
	State string
	// ResponseMode sets the "response_mode" query parameter.
	ResponseMode string
	// CodeChallenge sets the "code_challenge" query parameter.
	CodeChallenge string
	// CodeChallengeMethod sets the "code_challenge_method" query parameter.
	CodeChallengeMethod string
}
```

OAuthAuthorizeProjectClaimParams holds query parameters for [OAuthService.AuthorizeProjectClaim].

**Campos:**

- `ProjectRef` (`string`): ProjectRef sets the "project_ref" query parameter: Project ref.
- `ClientID` (`string`): ClientID sets the "client_id" query parameter.
- `ResponseType` (`string`): ResponseType sets the "response_type" query parameter.
- `RedirectURI` (`string`): RedirectURI sets the "redirect_uri" query parameter.
- `State` (`string`): State sets the "state" query parameter.
- `ResponseMode` (`string`): ResponseMode sets the "response_mode" query parameter.
- `CodeChallenge` (`string`): CodeChallenge sets the "code_challenge" query parameter.
- `CodeChallengeMethod` (`string`): CodeChallengeMethod sets the "code_challenge_method" query parameter.

#### `type OAuthService` (struct)

```go
type OAuthService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

OAuthService provides OAuth operations on the Supabase Management API.

**Métodos:**

```go
func (s *OAuthService) Authorize(ctx context.Context, params *OAuthAuthorizeParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params *OAuthAuthorizeParams`
- **Retornos:** `*Response`, `error`

Authorize calls GET /v1/oauth/authorize: Authorize user through oauth.

```go
func (s *OAuthService) AuthorizeProjectClaim(ctx context.Context, params *OAuthAuthorizeProjectClaimParams) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params *OAuthAuthorizeProjectClaimParams`
- **Retornos:** `*Response`, `error`

AuthorizeProjectClaim calls GET /v1/oauth/authorize/project-claim: Authorize user through oauth and claim a project.

```go
func (s *OAuthService) ExchangeProjectToken(ctx context.Context, ref string, body ProjectOAUTHTokenBody) (*ProjectOAUTHTokenResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body ProjectOAUTHTokenBody`
- **Retornos:** `*ProjectOAUTHTokenResponse`, `*Response`, `error`

ExchangeProjectToken calls POST /v1/projects/{ref}/oauth/token: Exchange a workload token for a short-lived project JWT.

```go
func (s *OAuthService) ExchangeToken(ctx context.Context, body OAUTHTokenBody) (*OAUTHTokenResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `body OAUTHTokenBody`
- **Retornos:** `*OAUTHTokenResponse`, `*Response`, `error`

ExchangeToken calls POST /v1/oauth/token: Exchange auth code for user's access and refresh token.

```go
func (s *OAuthService) RevokeToken(ctx context.Context, body OAUTHRevokeTokenBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `body OAUTHRevokeTokenBody`
- **Retornos:** `*Response`, `error`

RevokeToken calls POST /v1/oauth/revoke: Revoke oauth app authorization and it's corresponding tokens.

#### `type OrganizationMemberResponse` (struct)

```go
type OrganizationMemberResponse struct {
	// AvatarURL corresponds to the "avatar_url" API field.
	AvatarURL string `json:"avatar_url,omitempty"`
	// Email corresponds to the "email" API field.
	Email string `json:"email,omitempty"`
	// MFAEnabled corresponds to the "mfa_enabled" API field.
	MFAEnabled bool `json:"mfa_enabled"`
	// RoleName corresponds to the "role_name" API field.
	RoleName string `json:"role_name,omitempty"`
	// UserID corresponds to the "user_id" API field.
	UserID string `json:"user_id"`
	// UserName corresponds to the "user_name" API field.
	UserName string `json:"user_name"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

OrganizationMemberResponse represents the V1OrganizationMemberResponse_Output payload in the Supabase Management API.

**Campos:**

- `AvatarURL` (`string`) — tag ``json:"avatar_url,omitempty"``: AvatarURL corresponds to the "avatar_url" API field.
- `Email` (`string`) — tag ``json:"email,omitempty"``: Email corresponds to the "email" API field.
- `MFAEnabled` (`bool`) — tag ``json:"mfa_enabled"``: MFAEnabled corresponds to the "mfa_enabled" API field.
- `RoleName` (`string`) — tag ``json:"role_name,omitempty"``: RoleName corresponds to the "role_name" API field.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID corresponds to the "user_id" API field.
- `UserName` (`string`) — tag ``json:"user_name"``: UserName corresponds to the "user_name" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x OrganizationMemberResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes OrganizationMemberResponse merged with any unknown fields preserved in Extra.

```go
func (x *OrganizationMemberResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes OrganizationMemberResponse while preserving unknown fields in Extra.

#### `type OrganizationProjectClaimResponse` (struct)

```go
type OrganizationProjectClaimResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// CreatedBy corresponds to the "created_by" API field.
	CreatedBy string `json:"created_by"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt string `json:"expires_at"`
	// Preview corresponds to the "preview" API field.
	Preview OrganizationProjectClaimResponsePreview `json:"preview"`
	// Project corresponds to the "project" API field.
	Project OrganizationProjectClaimResponseProject `json:"project"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

OrganizationProjectClaimResponse represents the OrganizationProjectClaimResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `CreatedBy` (`string`) — tag ``json:"created_by"``: CreatedBy corresponds to the "created_by" API field.
- `ExpiresAt` (`string`) — tag ``json:"expires_at"``: ExpiresAt corresponds to the "expires_at" API field.
- `Preview` (`OrganizationProjectClaimResponsePreview`) — tag ``json:"preview"``: Preview corresponds to the "preview" API field.
- `Project` (`OrganizationProjectClaimResponseProject`) — tag ``json:"project"``: Project corresponds to the "project" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x OrganizationProjectClaimResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes OrganizationProjectClaimResponse merged with any unknown fields preserved in Extra.

```go
func (x *OrganizationProjectClaimResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes OrganizationProjectClaimResponse while preserving unknown fields in Extra.

#### `type OrganizationProjectClaimResponsePreview` (struct)

```go
type OrganizationProjectClaimResponsePreview struct {
	// Errors corresponds to the "errors" API field.
	Errors []OrganizationProjectClaimResponsePreviewErrorsItem `json:"errors"`
	// Info corresponds to the "info" API field.
	Info []OrganizationProjectClaimResponsePreviewInfoItem `json:"info"`
	// MembersExceedingFreeProjectLimit corresponds to the "members_exceeding_free_project_limit" API field.
	MembersExceedingFreeProjectLimit []OrganizationProjectClaimResponsePreviewMembersExceedingFreeProjectLimitItem `json:"members_exceeding_free_project_limit"`
	// SourceSubscriptionPlan corresponds to the "source_subscription_plan" API field.
	SourceSubscriptionPlan string `json:"source_subscription_plan"`
	// TargetSubscriptionPlan corresponds to the "target_subscription_plan" API field.
	TargetSubscriptionPlan string `json:"target_subscription_plan,omitempty"`
	// Valid corresponds to the "valid" API field.
	Valid bool `json:"valid"`
	// Warnings corresponds to the "warnings" API field.
	Warnings []OrganizationProjectClaimResponsePreviewWarningsItem `json:"warnings"`
}
```

OrganizationProjectClaimResponsePreview represents the OrganizationProjectClaimResponse.preview payload in the Supabase Management API.

**Campos:**

- `Errors` (`[]OrganizationProjectClaimResponsePreviewErrorsItem`) — tag ``json:"errors"``: Errors corresponds to the "errors" API field.
- `Info` (`[]OrganizationProjectClaimResponsePreviewInfoItem`) — tag ``json:"info"``: Info corresponds to the "info" API field.
- `MembersExceedingFreeProjectLimit` (`[]OrganizationProjectClaimResponsePreviewMembersExceedingFreeProjectLimitItem`) — tag ``json:"members_exceeding_free_project_limit"``: MembersExceedingFreeProjectLimit corresponds to the "members_exceeding_free_project_limit" API field.
- `SourceSubscriptionPlan` (`string`) — tag ``json:"source_subscription_plan"``: SourceSubscriptionPlan corresponds to the "source_subscription_plan" API field.
- `TargetSubscriptionPlan` (`string`) — tag ``json:"target_subscription_plan,omitempty"``: TargetSubscriptionPlan corresponds to the "target_subscription_plan" API field.
- `Valid` (`bool`) — tag ``json:"valid"``: Valid corresponds to the "valid" API field.
- `Warnings` (`[]OrganizationProjectClaimResponsePreviewWarningsItem`) — tag ``json:"warnings"``: Warnings corresponds to the "warnings" API field.

#### `type OrganizationProjectClaimResponsePreviewErrorsItem` (struct)

```go
type OrganizationProjectClaimResponsePreviewErrorsItem struct {
	// Key corresponds to the "key" API field.
	Key string `json:"key"`
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
}
```

OrganizationProjectClaimResponsePreviewErrorsItem represents the OrganizationProjectClaimResponsePreview.errorsItem payload in the Supabase Management API.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key corresponds to the "key" API field.
- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.

#### `type OrganizationProjectClaimResponsePreviewInfoItem` (struct)

```go
type OrganizationProjectClaimResponsePreviewInfoItem struct {
	// Key corresponds to the "key" API field.
	Key string `json:"key"`
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
}
```

OrganizationProjectClaimResponsePreviewInfoItem represents the OrganizationProjectClaimResponsePreview.infoItem payload in the Supabase Management API.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key corresponds to the "key" API field.
- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.

#### `type OrganizationProjectClaimResponsePreviewMembersExceedingFreeProjectLimitItem` (struct)

```go
type OrganizationProjectClaimResponsePreviewMembersExceedingFreeProjectLimitItem struct {
	// Limit corresponds to the "limit" API field.
	Limit float64 `json:"limit"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}
```

OrganizationProjectClaimResponsePreviewMembersExceedingFreeProjectLimitItem represents the OrganizationProjectClaimResponsePreview.members_exceeding_free_project_limitItem payload in the Supabase Management API.

**Campos:**

- `Limit` (`float64`) — tag ``json:"limit"``: Limit corresponds to the "limit" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.

#### `type OrganizationProjectClaimResponsePreviewWarningsItem` (struct)

```go
type OrganizationProjectClaimResponsePreviewWarningsItem struct {
	// Key corresponds to the "key" API field.
	Key string `json:"key"`
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
}
```

OrganizationProjectClaimResponsePreviewWarningsItem represents the OrganizationProjectClaimResponsePreview.warningsItem payload in the Supabase Management API.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key corresponds to the "key" API field.
- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.

#### `type OrganizationProjectClaimResponseProject` (struct)

```go
type OrganizationProjectClaimResponseProject struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Ref corresponds to the "ref" API field.
	Ref string `json:"ref"`
}
```

OrganizationProjectClaimResponseProject represents the OrganizationProjectClaimResponse.project payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Ref` (`string`) — tag ``json:"ref"``: Ref corresponds to the "ref" API field.

#### `type OrganizationProjectsResponse` (struct)

```go
type OrganizationProjectsResponse struct {
	// Pagination corresponds to the "pagination" API field.
	Pagination OrganizationProjectsResponsePagination `json:"pagination"`
	// Projects corresponds to the "projects" API field.
	Projects []OrganizationProjectsResponseProjectsItem `json:"projects"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

OrganizationProjectsResponse represents the OrganizationProjectsResponse_Output payload in the Supabase Management API.

**Campos:**

- `Pagination` (`OrganizationProjectsResponsePagination`) — tag ``json:"pagination"``: Pagination corresponds to the "pagination" API field.
- `Projects` (`[]OrganizationProjectsResponseProjectsItem`) — tag ``json:"projects"``: Projects corresponds to the "projects" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x OrganizationProjectsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes OrganizationProjectsResponse merged with any unknown fields preserved in Extra.

```go
func (x *OrganizationProjectsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes OrganizationProjectsResponse while preserving unknown fields in Extra.

#### `type OrganizationProjectsResponsePagination` (struct)

```go
type OrganizationProjectsResponsePagination struct {
	// Count is total number of projects. Use this to calculate the total number of pages.
	Count float64 `json:"count"`
	// Limit is maximum number of projects per page.
	Limit float64 `json:"limit"`
	// Offset is number of projects skipped in this response.
	Offset float64 `json:"offset"`
}
```

OrganizationProjectsResponsePagination represents the OrganizationProjectsResponse.pagination payload in the Supabase Management API.

**Campos:**

- `Count` (`float64`) — tag ``json:"count"``: Count is total number of projects. Use this to calculate the total number of pages.
- `Limit` (`float64`) — tag ``json:"limit"``: Limit is maximum number of projects per page.
- `Offset` (`float64`) — tag ``json:"offset"``: Offset is number of projects skipped in this response.

#### `type OrganizationProjectsResponseProjectsItem` (struct)

```go
type OrganizationProjectsResponseProjectsItem struct {
	// CloudProvider corresponds to the "cloud_provider" API field.
	CloudProvider string `json:"cloud_provider"`
	// Databases corresponds to the "databases" API field.
	Databases []OrganizationProjectsResponseProjectsItemDatabasesItem `json:"databases"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// IsBranch corresponds to the "is_branch" API field.
	IsBranch bool `json:"is_branch"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Ref corresponds to the "ref" API field.
	Ref string `json:"ref"`
	// Region corresponds to the "region" API field.
	Region string `json:"region"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
}
```

OrganizationProjectsResponseProjectsItem represents the OrganizationProjectsResponse.projectsItem payload in the Supabase Management API.

**Campos:**

- `CloudProvider` (`string`) — tag ``json:"cloud_provider"``: CloudProvider corresponds to the "cloud_provider" API field.
- `Databases` (`[]OrganizationProjectsResponseProjectsItemDatabasesItem`) — tag ``json:"databases"``: Databases corresponds to the "databases" API field.
- `InsertedAt` (`string`) — tag ``json:"inserted_at"``: InsertedAt corresponds to the "inserted_at" API field.
- `IsBranch` (`bool`) — tag ``json:"is_branch"``: IsBranch corresponds to the "is_branch" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Ref` (`string`) — tag ``json:"ref"``: Ref corresponds to the "ref" API field.
- `Region` (`string`) — tag ``json:"region"``: Region corresponds to the "region" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.

#### `type OrganizationProjectsResponseProjectsItemDatabasesItem` (struct)

```go
type OrganizationProjectsResponseProjectsItemDatabasesItem struct {
	// CloudProvider corresponds to the "cloud_provider" API field.
	CloudProvider string `json:"cloud_provider"`
	// DiskLastModifiedAt corresponds to the "disk_last_modified_at" API field.
	DiskLastModifiedAt string `json:"disk_last_modified_at,omitempty"`
	// DiskThroughputMbps corresponds to the "disk_throughput_mbps" API field.
	DiskThroughputMbps float64 `json:"disk_throughput_mbps,omitempty"`
	// DiskType corresponds to the "disk_type" API field.
	DiskType string `json:"disk_type,omitempty"`
	// DiskVolumeSizeGB corresponds to the "disk_volume_size_gb" API field.
	DiskVolumeSizeGB float64 `json:"disk_volume_size_gb,omitempty"`
	// Identifier corresponds to the "identifier" API field.
	Identifier string `json:"identifier"`
	// InfraComputeSize corresponds to the "infra_compute_size" API field.
	InfraComputeSize string `json:"infra_compute_size,omitempty"`
	// Region corresponds to the "region" API field.
	Region string `json:"region"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

OrganizationProjectsResponseProjectsItemDatabasesItem represents the OrganizationProjectsResponseProjectsItem.databasesItem payload in the Supabase Management API.

**Campos:**

- `CloudProvider` (`string`) — tag ``json:"cloud_provider"``: CloudProvider corresponds to the "cloud_provider" API field.
- `DiskLastModifiedAt` (`string`) — tag ``json:"disk_last_modified_at,omitempty"``: DiskLastModifiedAt corresponds to the "disk_last_modified_at" API field.
- `DiskThroughputMbps` (`float64`) — tag ``json:"disk_throughput_mbps,omitempty"``: DiskThroughputMbps corresponds to the "disk_throughput_mbps" API field.
- `DiskType` (`string`) — tag ``json:"disk_type,omitempty"``: DiskType corresponds to the "disk_type" API field.
- `DiskVolumeSizeGB` (`float64`) — tag ``json:"disk_volume_size_gb,omitempty"``: DiskVolumeSizeGB corresponds to the "disk_volume_size_gb" API field.
- `Identifier` (`string`) — tag ``json:"identifier"``: Identifier corresponds to the "identifier" API field.
- `InfraComputeSize` (`string`) — tag ``json:"infra_compute_size,omitempty"``: InfraComputeSize corresponds to the "infra_compute_size" API field.
- `Region` (`string`) — tag ``json:"region"``: Region corresponds to the "region" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type OrganizationResponseV1` (struct)

```go
type OrganizationResponseV1 struct {
	// ID is deprecated: Use `slug` instead.
	ID string `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug is organization slug.
	Slug string `json:"slug"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

OrganizationResponseV1 represents the OrganizationResponseV1_Output payload in the Supabase Management API.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is deprecated: Use `slug` instead.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Slug` (`string`) — tag ``json:"slug"``: Slug is organization slug.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x OrganizationResponseV1) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes OrganizationResponseV1 merged with any unknown fields preserved in Extra.

```go
func (x *OrganizationResponseV1) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes OrganizationResponseV1 while preserving unknown fields in Extra.

#### `type OrganizationSlugResponse` (struct)

```go
type OrganizationSlugResponse struct {
	// AllowedReleaseChannels corresponds to the "allowed_release_channels" API field.
	AllowedReleaseChannels []string `json:"allowed_release_channels"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// OptInTags corresponds to the "opt_in_tags" API field.
	OptInTags []json.RawMessage `json:"opt_in_tags"`
	// Plan corresponds to the "plan" API field.
	Plan string `json:"plan,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

OrganizationSlugResponse represents the V1OrganizationSlugResponse_Output payload in the Supabase Management API.

**Campos:**

- `AllowedReleaseChannels` (`[]string`) — tag ``json:"allowed_release_channels"``: AllowedReleaseChannels corresponds to the "allowed_release_channels" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `OptInTags` (`[]json.RawMessage`) — tag ``json:"opt_in_tags"``: OptInTags corresponds to the "opt_in_tags" API field.
- `Plan` (`string`) — tag ``json:"plan,omitempty"``: Plan corresponds to the "plan" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x OrganizationSlugResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes OrganizationSlugResponse merged with any unknown fields preserved in Extra.

```go
func (x *OrganizationSlugResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes OrganizationSlugResponse while preserving unknown fields in Extra.

#### `type OrganizationsService` (struct)

```go
type OrganizationsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

OrganizationsService provides Organizations operations on the Supabase Management API.

**Métodos:**

```go
func (s *OrganizationsService) ClaimProjectByOrganization(ctx context.Context, slug string, token string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `token string`
- **Retornos:** `*Response`, `error`

ClaimProjectByOrganization calls POST /v1/organizations/{slug}/project-claim/{token}: Claims project for the specified organization.

```go
func (s *OrganizationsService) CreateOrganization(ctx context.Context, body CreateOrganizationV1) (*OrganizationResponseV1, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `body CreateOrganizationV1`
- **Retornos:** `*OrganizationResponseV1`, `*Response`, `error`

CreateOrganization calls POST /v1/organizations: Create an organization.

```go
func (s *OrganizationsService) GetOrganization(ctx context.Context, slug string) (*OrganizationSlugResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `*OrganizationSlugResponse`, `*Response`, `error`

GetOrganization calls GET /v1/organizations/{slug}: Gets information about the organization.

```go
func (s *OrganizationsService) GetOrganizationEntitlements(ctx context.Context, slug string) (*ListEntitlementsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `*ListEntitlementsResponse`, `*Response`, `error`

GetOrganizationEntitlements calls GET /v1/organizations/{slug}/entitlements: Get entitlements for an organization.

```go
func (s *OrganizationsService) GetOrganizationProjectClaim(ctx context.Context, slug string, token string) (*OrganizationProjectClaimResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `token string`
- **Retornos:** `*OrganizationProjectClaimResponse`, `*Response`, `error`

GetOrganizationProjectClaim calls GET /v1/organizations/{slug}/project-claim/{token}: Gets project details for the specified organization and claim token.

```go
func (s *OrganizationsService) ListOrganizationMembers(ctx context.Context, slug string) ([]OrganizationMemberResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `[]OrganizationMemberResponse`, `*Response`, `error`

ListOrganizationMembers calls GET /v1/organizations/{slug}/members: List members of an organization.

```go
func (s *OrganizationsService) ListOrganizations(ctx context.Context) ([]OrganizationResponseV1, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]OrganizationResponseV1`, `*Response`, `error`

ListOrganizations calls GET /v1/organizations: List all organizations.

#### `type PatchMigrationBody` (struct)

```go
type PatchMigrationBody struct {
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Rollback corresponds to the "rollback" API field.
	Rollback *string `json:"rollback,omitempty"`
}
```

PatchMigrationBody represents the V1PatchMigrationBody payload in the Supabase Management API.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Rollback` (`*string`) — tag ``json:"rollback,omitempty"``: Rollback corresponds to the "rollback" API field.

#### `type PgbouncerConfigResponse` (struct)

```go
type PgbouncerConfigResponse struct {
	// ConnectionString corresponds to the "connection_string" API field.
	ConnectionString Secret `json:"connection_string,omitzero"`
	// DefaultPoolSize corresponds to the "default_pool_size" API field.
	DefaultPoolSize int64 `json:"default_pool_size,omitempty"`
	// IgnoreStartupParameters corresponds to the "ignore_startup_parameters" API field.
	IgnoreStartupParameters string `json:"ignore_startup_parameters,omitempty"`
	// MaxClientConn corresponds to the "max_client_conn" API field.
	MaxClientConn int64 `json:"max_client_conn,omitempty"`
	// PoolMode corresponds to the "pool_mode" API field.
	PoolMode string `json:"pool_mode,omitempty"`
	// QueryWaitTimeout corresponds to the "query_wait_timeout" API field.
	QueryWaitTimeout int64 `json:"query_wait_timeout,omitempty"`
	// ReservePoolSize corresponds to the "reserve_pool_size" API field.
	ReservePoolSize int64 `json:"reserve_pool_size,omitempty"`
	// ServerIdleTimeout corresponds to the "server_idle_timeout" API field.
	ServerIdleTimeout int64 `json:"server_idle_timeout,omitempty"`
	// ServerLifetime corresponds to the "server_lifetime" API field.
	ServerLifetime int64 `json:"server_lifetime,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PgbouncerConfigResponse represents the V1PgbouncerConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `ConnectionString` (`Secret`) — tag ``json:"connection_string,omitzero"``: ConnectionString corresponds to the "connection_string" API field.
- `DefaultPoolSize` (`int64`) — tag ``json:"default_pool_size,omitempty"``: DefaultPoolSize corresponds to the "default_pool_size" API field.
- `IgnoreStartupParameters` (`string`) — tag ``json:"ignore_startup_parameters,omitempty"``: IgnoreStartupParameters corresponds to the "ignore_startup_parameters" API field.
- `MaxClientConn` (`int64`) — tag ``json:"max_client_conn,omitempty"``: MaxClientConn corresponds to the "max_client_conn" API field.
- `PoolMode` (`string`) — tag ``json:"pool_mode,omitempty"``: PoolMode corresponds to the "pool_mode" API field.
- `QueryWaitTimeout` (`int64`) — tag ``json:"query_wait_timeout,omitempty"``: QueryWaitTimeout corresponds to the "query_wait_timeout" API field.
- `ReservePoolSize` (`int64`) — tag ``json:"reserve_pool_size,omitempty"``: ReservePoolSize corresponds to the "reserve_pool_size" API field.
- `ServerIdleTimeout` (`int64`) — tag ``json:"server_idle_timeout,omitempty"``: ServerIdleTimeout corresponds to the "server_idle_timeout" API field.
- `ServerLifetime` (`int64`) — tag ``json:"server_lifetime,omitempty"``: ServerLifetime corresponds to the "server_lifetime" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x PgbouncerConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes PgbouncerConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *PgbouncerConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes PgbouncerConfigResponse while preserving unknown fields in Extra.

#### `type PgsodiumConfigResponse` (struct)

```go
type PgsodiumConfigResponse struct {
	// RootKey is the pgsodium root key: 32 bytes, hex-encoded (64 characters).
	RootKey Secret `json:"root_key"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PgsodiumConfigResponse represents the PgsodiumConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `RootKey` (`Secret`) — tag ``json:"root_key"``: RootKey is the pgsodium root key: 32 bytes, hex-encoded (64 characters).
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x PgsodiumConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes PgsodiumConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *PgsodiumConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes PgsodiumConfigResponse while preserving unknown fields in Extra.

#### `type PlanGateErrorBody` (struct)

```go
type PlanGateErrorBody struct {
	// Error is present on entitlement denials. Other errors with this status code (validation, billing state) carry only message.
	Error *PlanGateErrorBodyError `json:"error,omitempty"`
	// Message is human-readable explanation of the plan gate.
	Message string `json:"message"`
}
```

PlanGateErrorBody represents the PlanGateErrorBody payload in the Supabase Management API.

**Campos:**

- `Error` (`*PlanGateErrorBodyError`) — tag ``json:"error,omitempty"``: Error is present on entitlement denials. Other errors with this status code (validation, billing state) carry only message.
- `Message` (`string`) — tag ``json:"message"``: Message is human-readable explanation of the plan gate.

#### `type PlanGateErrorBodyError` (struct)

```go
type PlanGateErrorBodyError struct {
	// Code is machine-readable marker for plan-gated denials.
	Code string `json:"code"`
	// Feature is entitlement feature key that failed the check.
	Feature string `json:"feature"`
	// UpgradeURL is dashboard URL where the feature can be unlocked: the organization billing page, or the project add-ons page when a per-project add-on is missing. Present when the organization or project is resolvable.
	UpgradeURL *string `json:"upgrade_url,omitempty"`
}
```

PlanGateErrorBodyError represents the PlanGateErrorBody.error payload in the Supabase Management API.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code is machine-readable marker for plan-gated denials.
- `Feature` (`string`) — tag ``json:"feature"``: Feature is entitlement feature key that failed the check.
- `UpgradeURL` (`*string`) — tag ``json:"upgrade_url,omitempty"``: UpgradeURL is dashboard URL where the feature can be unlocked: the organization billing page, or the project add-ons page when a per-project add-on is missing. Present when the organization or project is resolvable.

#### `type PostProjectLogsBody` (struct)

```go
type PostProjectLogsBody struct {
	// IsoTimestampEnd corresponds to the "iso_timestamp_end" API field.
	IsoTimestampEnd *string `json:"iso_timestamp_end,omitempty"`
	// IsoTimestampStart corresponds to the "iso_timestamp_start" API field.
	IsoTimestampStart *string `json:"iso_timestamp_start,omitempty"`
	// Lql is custom LQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
	Lql *string `json:"lql,omitempty"`
	// SQL is custom SQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
	SQL *string `json:"sql,omitempty"`
}
```

PostProjectLogsBody represents the V1PostProjectLogsBody payload in the Supabase Management API.

**Campos:**

- `IsoTimestampEnd` (`*string`) — tag ``json:"iso_timestamp_end,omitempty"``: IsoTimestampEnd corresponds to the "iso_timestamp_end" API field.
- `IsoTimestampStart` (`*string`) — tag ``json:"iso_timestamp_start,omitempty"``: IsoTimestampStart corresponds to the "iso_timestamp_start" API field.
- `Lql` (`*string`) — tag ``json:"lql,omitempty"``: Lql is custom LQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
- `SQL` (`*string`) — tag ``json:"sql,omitempty"``: SQL is custom SQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.

#### `type PostgRESTService` (struct)

```go
type PostgRESTService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

PostgRESTService provides Rest operations on the Supabase Management API.

**Métodos:**

```go
func (s *PostgRESTService) GetPostgrestServiceConfig(ctx context.Context, ref string) (*PostgrestConfigWithJwtsecretResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*PostgrestConfigWithJwtsecretResponse`, `*Response`, `error`

GetPostgrestServiceConfig calls GET /v1/projects/{ref}/postgrest: Gets project's postgrest config.

```go
func (s *PostgRESTService) UpdatePostgrestServiceConfig(ctx context.Context, ref string, body UpdatePostgrestConfigBody) (*PostgrestConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdatePostgrestConfigBody`
- **Retornos:** `*PostgrestConfigResponse`, `*Response`, `error`

UpdatePostgrestServiceConfig calls PATCH /v1/projects/{ref}/postgrest: Updates project's postgrest config.

#### `type PostgresConfigResponse` (struct)

```go
type PostgresConfigResponse struct {
	// AutovacuumMaxWorkers corresponds to the "autovacuum_max_workers" API field.
	AutovacuumMaxWorkers int64 `json:"autovacuum_max_workers,omitempty"`
	// AutovacuumWorkMem corresponds to the "autovacuum_work_mem" API field.
	AutovacuumWorkMem string `json:"autovacuum_work_mem,omitempty"`
	// CheckpointTimeout is default unit: s.
	CheckpointTimeout string `json:"checkpoint_timeout,omitempty"`
	// CronLogStatement corresponds to the "cron.log_statement" API field.
	CronLogStatement bool `json:"cron.log_statement,omitempty"`
	// EffectiveCacheSize corresponds to the "effective_cache_size" API field.
	EffectiveCacheSize string `json:"effective_cache_size,omitempty"`
	// HotStandbyFeedback corresponds to the "hot_standby_feedback" API field.
	HotStandbyFeedback bool `json:"hot_standby_feedback,omitempty"`
	// LogAutovacuumMinDuration is default unit: ms.
	LogAutovacuumMinDuration string `json:"log_autovacuum_min_duration,omitempty"`
	// LogCheckpoints corresponds to the "log_checkpoints" API field.
	LogCheckpoints bool `json:"log_checkpoints,omitempty"`
	// LogConnections corresponds to the "log_connections" API field.
	LogConnections bool `json:"log_connections,omitempty"`
	// LogDisconnections corresponds to the "log_disconnections" API field.
	LogDisconnections bool `json:"log_disconnections,omitempty"`
	// LogDuration corresponds to the "log_duration" API field.
	LogDuration bool `json:"log_duration,omitempty"`
	// LogLockWaits corresponds to the "log_lock_waits" API field.
	LogLockWaits bool `json:"log_lock_waits,omitempty"`
	// LogRecoveryConflictWaits corresponds to the "log_recovery_conflict_waits" API field.
	LogRecoveryConflictWaits bool `json:"log_recovery_conflict_waits,omitempty"`
	// LogReplicationCommands corresponds to the "log_replication_commands" API field.
	LogReplicationCommands bool `json:"log_replication_commands,omitempty"`
	// LogStartupProgressInterval is default unit: ms.
	LogStartupProgressInterval string `json:"log_startup_progress_interval,omitempty"`
	// LogTempFiles corresponds to the "log_temp_files" API field.
	LogTempFiles string `json:"log_temp_files,omitempty"`
	// LogicalDecodingWorkMem corresponds to the "logical_decoding_work_mem" API field.
	LogicalDecodingWorkMem string `json:"logical_decoding_work_mem,omitempty"`
	// MaintenanceWorkMem corresponds to the "maintenance_work_mem" API field.
	MaintenanceWorkMem string `json:"maintenance_work_mem,omitempty"`
	// MaxConnections corresponds to the "max_connections" API field.
	MaxConnections int64 `json:"max_connections,omitempty"`
	// MaxLocksPerTransaction corresponds to the "max_locks_per_transaction" API field.
	MaxLocksPerTransaction int64 `json:"max_locks_per_transaction,omitempty"`
	// MaxLogicalReplicationWorkers corresponds to the "max_logical_replication_workers" API field.
	MaxLogicalReplicationWorkers int64 `json:"max_logical_replication_workers,omitempty"`
	// MaxParallelMaintenanceWorkers corresponds to the "max_parallel_maintenance_workers" API field.
	MaxParallelMaintenanceWorkers int64 `json:"max_parallel_maintenance_workers,omitempty"`
	// MaxParallelWorkers corresponds to the "max_parallel_workers" API field.
	MaxParallelWorkers int64 `json:"max_parallel_workers,omitempty"`
	// MaxParallelWorkersPerGather corresponds to the "max_parallel_workers_per_gather" API field.
	MaxParallelWorkersPerGather int64 `json:"max_parallel_workers_per_gather,omitempty"`
	// MaxReplicationSlots corresponds to the "max_replication_slots" API field.
	MaxReplicationSlots int64 `json:"max_replication_slots,omitempty"`
	// MaxSlotWalKeepSize corresponds to the "max_slot_wal_keep_size" API field.
	MaxSlotWalKeepSize string `json:"max_slot_wal_keep_size,omitempty"`
	// MaxStandbyArchiveDelay corresponds to the "max_standby_archive_delay" API field.
	MaxStandbyArchiveDelay string `json:"max_standby_archive_delay,omitempty"`
	// MaxStandbyStreamingDelay corresponds to the "max_standby_streaming_delay" API field.
	MaxStandbyStreamingDelay string `json:"max_standby_streaming_delay,omitempty"`
	// MaxSyncWorkersPerSubscription corresponds to the "max_sync_workers_per_subscription" API field.
	MaxSyncWorkersPerSubscription int64 `json:"max_sync_workers_per_subscription,omitempty"`
	// MaxWalSenders corresponds to the "max_wal_senders" API field.
	MaxWalSenders int64 `json:"max_wal_senders,omitempty"`
	// MaxWalSize corresponds to the "max_wal_size" API field.
	MaxWalSize string `json:"max_wal_size,omitempty"`
	// MaxWorkerProcesses corresponds to the "max_worker_processes" API field.
	MaxWorkerProcesses int64 `json:"max_worker_processes,omitempty"`
	// PGNetBatchSize corresponds to the "pg_net.batch_size" API field.
	PGNetBatchSize int64 `json:"pg_net.batch_size,omitempty"`
	// PGStatStatementsMax corresponds to the "pg_stat_statements.max" API field.
	PGStatStatementsMax int64 `json:"pg_stat_statements.max,omitempty"`
	// SessionReplicationRole corresponds to the "session_replication_role" API field.
	SessionReplicationRole string `json:"session_replication_role,omitempty"`
	// SharedBuffers corresponds to the "shared_buffers" API field.
	SharedBuffers string `json:"shared_buffers,omitempty"`
	// StatementTimeout is default unit: ms.
	StatementTimeout string `json:"statement_timeout,omitempty"`
	// TrackActivityQuerySize corresponds to the "track_activity_query_size" API field.
	TrackActivityQuerySize string `json:"track_activity_query_size,omitempty"`
	// TrackCommitTimestamp corresponds to the "track_commit_timestamp" API field.
	TrackCommitTimestamp bool `json:"track_commit_timestamp,omitempty"`
	// WalKeepSize corresponds to the "wal_keep_size" API field.
	WalKeepSize string `json:"wal_keep_size,omitempty"`
	// WalSenderTimeout is default unit: ms.
	WalSenderTimeout string `json:"wal_sender_timeout,omitempty"`
	// WorkMem corresponds to the "work_mem" API field.
	WorkMem string `json:"work_mem,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PostgresConfigResponse represents the PostgresConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `AutovacuumMaxWorkers` (`int64`) — tag ``json:"autovacuum_max_workers,omitempty"``: AutovacuumMaxWorkers corresponds to the "autovacuum_max_workers" API field.
- `AutovacuumWorkMem` (`string`) — tag ``json:"autovacuum_work_mem,omitempty"``: AutovacuumWorkMem corresponds to the "autovacuum_work_mem" API field.
- `CheckpointTimeout` (`string`) — tag ``json:"checkpoint_timeout,omitempty"``: CheckpointTimeout is default unit: s.
- `CronLogStatement` (`bool`) — tag ``json:"cron.log_statement,omitempty"``: CronLogStatement corresponds to the "cron.log_statement" API field.
- `EffectiveCacheSize` (`string`) — tag ``json:"effective_cache_size,omitempty"``: EffectiveCacheSize corresponds to the "effective_cache_size" API field.
- `HotStandbyFeedback` (`bool`) — tag ``json:"hot_standby_feedback,omitempty"``: HotStandbyFeedback corresponds to the "hot_standby_feedback" API field.
- `LogAutovacuumMinDuration` (`string`) — tag ``json:"log_autovacuum_min_duration,omitempty"``: LogAutovacuumMinDuration is default unit: ms.
- `LogCheckpoints` (`bool`) — tag ``json:"log_checkpoints,omitempty"``: LogCheckpoints corresponds to the "log_checkpoints" API field.
- `LogConnections` (`bool`) — tag ``json:"log_connections,omitempty"``: LogConnections corresponds to the "log_connections" API field.
- `LogDisconnections` (`bool`) — tag ``json:"log_disconnections,omitempty"``: LogDisconnections corresponds to the "log_disconnections" API field.
- `LogDuration` (`bool`) — tag ``json:"log_duration,omitempty"``: LogDuration corresponds to the "log_duration" API field.
- `LogLockWaits` (`bool`) — tag ``json:"log_lock_waits,omitempty"``: LogLockWaits corresponds to the "log_lock_waits" API field.
- `LogRecoveryConflictWaits` (`bool`) — tag ``json:"log_recovery_conflict_waits,omitempty"``: LogRecoveryConflictWaits corresponds to the "log_recovery_conflict_waits" API field.
- `LogReplicationCommands` (`bool`) — tag ``json:"log_replication_commands,omitempty"``: LogReplicationCommands corresponds to the "log_replication_commands" API field.
- `LogStartupProgressInterval` (`string`) — tag ``json:"log_startup_progress_interval,omitempty"``: LogStartupProgressInterval is default unit: ms.
- `LogTempFiles` (`string`) — tag ``json:"log_temp_files,omitempty"``: LogTempFiles corresponds to the "log_temp_files" API field.
- `LogicalDecodingWorkMem` (`string`) — tag ``json:"logical_decoding_work_mem,omitempty"``: LogicalDecodingWorkMem corresponds to the "logical_decoding_work_mem" API field.
- `MaintenanceWorkMem` (`string`) — tag ``json:"maintenance_work_mem,omitempty"``: MaintenanceWorkMem corresponds to the "maintenance_work_mem" API field.
- `MaxConnections` (`int64`) — tag ``json:"max_connections,omitempty"``: MaxConnections corresponds to the "max_connections" API field.
- `MaxLocksPerTransaction` (`int64`) — tag ``json:"max_locks_per_transaction,omitempty"``: MaxLocksPerTransaction corresponds to the "max_locks_per_transaction" API field.
- `MaxLogicalReplicationWorkers` (`int64`) — tag ``json:"max_logical_replication_workers,omitempty"``: MaxLogicalReplicationWorkers corresponds to the "max_logical_replication_workers" API field.
- `MaxParallelMaintenanceWorkers` (`int64`) — tag ``json:"max_parallel_maintenance_workers,omitempty"``: MaxParallelMaintenanceWorkers corresponds to the "max_parallel_maintenance_workers" API field.
- `MaxParallelWorkers` (`int64`) — tag ``json:"max_parallel_workers,omitempty"``: MaxParallelWorkers corresponds to the "max_parallel_workers" API field.
- `MaxParallelWorkersPerGather` (`int64`) — tag ``json:"max_parallel_workers_per_gather,omitempty"``: MaxParallelWorkersPerGather corresponds to the "max_parallel_workers_per_gather" API field.
- `MaxReplicationSlots` (`int64`) — tag ``json:"max_replication_slots,omitempty"``: MaxReplicationSlots corresponds to the "max_replication_slots" API field.
- `MaxSlotWalKeepSize` (`string`) — tag ``json:"max_slot_wal_keep_size,omitempty"``: MaxSlotWalKeepSize corresponds to the "max_slot_wal_keep_size" API field.
- `MaxStandbyArchiveDelay` (`string`) — tag ``json:"max_standby_archive_delay,omitempty"``: MaxStandbyArchiveDelay corresponds to the "max_standby_archive_delay" API field.
- `MaxStandbyStreamingDelay` (`string`) — tag ``json:"max_standby_streaming_delay,omitempty"``: MaxStandbyStreamingDelay corresponds to the "max_standby_streaming_delay" API field.
- `MaxSyncWorkersPerSubscription` (`int64`) — tag ``json:"max_sync_workers_per_subscription,omitempty"``: MaxSyncWorkersPerSubscription corresponds to the "max_sync_workers_per_subscription" API field.
- `MaxWalSenders` (`int64`) — tag ``json:"max_wal_senders,omitempty"``: MaxWalSenders corresponds to the "max_wal_senders" API field.
- `MaxWalSize` (`string`) — tag ``json:"max_wal_size,omitempty"``: MaxWalSize corresponds to the "max_wal_size" API field.
- `MaxWorkerProcesses` (`int64`) — tag ``json:"max_worker_processes,omitempty"``: MaxWorkerProcesses corresponds to the "max_worker_processes" API field.
- `PGNetBatchSize` (`int64`) — tag ``json:"pg_net.batch_size,omitempty"``: PGNetBatchSize corresponds to the "pg_net.batch_size" API field.
- `PGStatStatementsMax` (`int64`) — tag ``json:"pg_stat_statements.max,omitempty"``: PGStatStatementsMax corresponds to the "pg_stat_statements.max" API field.
- `SessionReplicationRole` (`string`) — tag ``json:"session_replication_role,omitempty"``: SessionReplicationRole corresponds to the "session_replication_role" API field.
- `SharedBuffers` (`string`) — tag ``json:"shared_buffers,omitempty"``: SharedBuffers corresponds to the "shared_buffers" API field.
- `StatementTimeout` (`string`) — tag ``json:"statement_timeout,omitempty"``: StatementTimeout is default unit: ms.
- `TrackActivityQuerySize` (`string`) — tag ``json:"track_activity_query_size,omitempty"``: TrackActivityQuerySize corresponds to the "track_activity_query_size" API field.
- `TrackCommitTimestamp` (`bool`) — tag ``json:"track_commit_timestamp,omitempty"``: TrackCommitTimestamp corresponds to the "track_commit_timestamp" API field.
- `WalKeepSize` (`string`) — tag ``json:"wal_keep_size,omitempty"``: WalKeepSize corresponds to the "wal_keep_size" API field.
- `WalSenderTimeout` (`string`) — tag ``json:"wal_sender_timeout,omitempty"``: WalSenderTimeout is default unit: ms.
- `WorkMem` (`string`) — tag ``json:"work_mem,omitempty"``: WorkMem corresponds to the "work_mem" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x PostgresConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes PostgresConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *PostgresConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes PostgresConfigResponse while preserving unknown fields in Extra.

#### `type PostgrestConfigResponse` (struct)

```go
type PostgrestConfigResponse struct {
	// DBExtraSearchPath corresponds to the "db_extra_search_path" API field.
	DBExtraSearchPath string `json:"db_extra_search_path"`
	// DBPool is if `null`, the value is automatically configured based on compute size.
	DBPool int64 `json:"db_pool,omitempty"`
	// DBPoolAcquisitionTimeout is if `null`, the value is automatically configured to 10.
	DBPoolAcquisitionTimeout int64 `json:"db_pool_acquisition_timeout,omitempty"`
	// DBPoolMaxIdletime is if `null`, the value is automatically configured to 30.
	DBPoolMaxIdletime int64 `json:"db_pool_max_idletime,omitempty"`
	// DBPoolMaxLifetime is if `null`, the value is automatically configured to 1800.
	DBPoolMaxLifetime int64 `json:"db_pool_max_lifetime,omitempty"`
	// DBSchema corresponds to the "db_schema" API field.
	DBSchema string `json:"db_schema"`
	// MaxRows corresponds to the "max_rows" API field.
	MaxRows int64 `json:"max_rows"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PostgrestConfigResponse represents the V1PostgrestConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `DBExtraSearchPath` (`string`) — tag ``json:"db_extra_search_path"``: DBExtraSearchPath corresponds to the "db_extra_search_path" API field.
- `DBPool` (`int64`) — tag ``json:"db_pool,omitempty"``: DBPool is if `null`, the value is automatically configured based on compute size.
- `DBPoolAcquisitionTimeout` (`int64`) — tag ``json:"db_pool_acquisition_timeout,omitempty"``: DBPoolAcquisitionTimeout is if `null`, the value is automatically configured to 10.
- `DBPoolMaxIdletime` (`int64`) — tag ``json:"db_pool_max_idletime,omitempty"``: DBPoolMaxIdletime is if `null`, the value is automatically configured to 30.
- `DBPoolMaxLifetime` (`int64`) — tag ``json:"db_pool_max_lifetime,omitempty"``: DBPoolMaxLifetime is if `null`, the value is automatically configured to 1800.
- `DBSchema` (`string`) — tag ``json:"db_schema"``: DBSchema corresponds to the "db_schema" API field.
- `MaxRows` (`int64`) — tag ``json:"max_rows"``: MaxRows corresponds to the "max_rows" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x PostgrestConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes PostgrestConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *PostgrestConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes PostgrestConfigResponse while preserving unknown fields in Extra.

#### `type PostgrestConfigWithJwtsecretResponse` (struct)

```go
type PostgrestConfigWithJwtsecretResponse struct {
	// DBExtraSearchPath corresponds to the "db_extra_search_path" API field.
	DBExtraSearchPath string `json:"db_extra_search_path"`
	// DBPool is if `null`, the value is automatically configured based on compute size.
	DBPool int64 `json:"db_pool,omitempty"`
	// DBPoolAcquisitionTimeout is if `null`, the value is automatically configured to 10.
	DBPoolAcquisitionTimeout int64 `json:"db_pool_acquisition_timeout,omitempty"`
	// DBPoolMaxIdletime is if `null`, the value is automatically configured to 30.
	DBPoolMaxIdletime int64 `json:"db_pool_max_idletime,omitempty"`
	// DBPoolMaxLifetime is if `null`, the value is automatically configured to 1800.
	DBPoolMaxLifetime int64 `json:"db_pool_max_lifetime,omitempty"`
	// DBSchema corresponds to the "db_schema" API field.
	DBSchema string `json:"db_schema"`
	// JWTSecret corresponds to the "jwt_secret" API field.
	JWTSecret Secret `json:"jwt_secret,omitzero"`
	// MaxRows corresponds to the "max_rows" API field.
	MaxRows int64 `json:"max_rows"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

PostgrestConfigWithJwtsecretResponse represents the PostgrestConfigWithJWTSecretResponse_Output payload in the Supabase Management API.

**Campos:**

- `DBExtraSearchPath` (`string`) — tag ``json:"db_extra_search_path"``: DBExtraSearchPath corresponds to the "db_extra_search_path" API field.
- `DBPool` (`int64`) — tag ``json:"db_pool,omitempty"``: DBPool is if `null`, the value is automatically configured based on compute size.
- `DBPoolAcquisitionTimeout` (`int64`) — tag ``json:"db_pool_acquisition_timeout,omitempty"``: DBPoolAcquisitionTimeout is if `null`, the value is automatically configured to 10.
- `DBPoolMaxIdletime` (`int64`) — tag ``json:"db_pool_max_idletime,omitempty"``: DBPoolMaxIdletime is if `null`, the value is automatically configured to 30.
- `DBPoolMaxLifetime` (`int64`) — tag ``json:"db_pool_max_lifetime,omitempty"``: DBPoolMaxLifetime is if `null`, the value is automatically configured to 1800.
- `DBSchema` (`string`) — tag ``json:"db_schema"``: DBSchema corresponds to the "db_schema" API field.
- `JWTSecret` (`Secret`) — tag ``json:"jwt_secret,omitzero"``: JWTSecret corresponds to the "jwt_secret" API field.
- `MaxRows` (`int64`) — tag ``json:"max_rows"``: MaxRows corresponds to the "max_rows" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x PostgrestConfigWithJwtsecretResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes PostgrestConfigWithJwtsecretResponse merged with any unknown fields preserved in Extra.

```go
func (x *PostgrestConfigWithJwtsecretResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes PostgrestConfigWithJwtsecretResponse while preserving unknown fields in Extra.

#### `type ProfileResponse` (struct)

```go
type ProfileResponse struct {
	// GotrueID corresponds to the "gotrue_id" API field.
	GotrueID string `json:"gotrue_id"`
	// PrimaryEmail corresponds to the "primary_email" API field.
	PrimaryEmail string `json:"primary_email,omitempty"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProfileResponse represents the V1ProfileResponse_Output payload in the Supabase Management API.

**Campos:**

- `GotrueID` (`string`) — tag ``json:"gotrue_id"``: GotrueID corresponds to the "gotrue_id" API field.
- `PrimaryEmail` (`string`) — tag ``json:"primary_email,omitempty"``: PrimaryEmail corresponds to the "primary_email" API field.
- `Username` (`string`) — tag ``json:"username"``: Username corresponds to the "username" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ProfileResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProfileResponse merged with any unknown fields preserved in Extra.

```go
func (x *ProfileResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProfileResponse while preserving unknown fields in Extra.

#### `type ProfileService` (struct)

```go
type ProfileService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

ProfileService provides Profile operations on the Supabase Management API.

**Métodos:**

```go
func (s *ProfileService) GetProfile(ctx context.Context) (*ProfileResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*ProfileResponse`, `*Response`, `error`

GetProfile calls GET /v1/profile: Gets the user's profile.

#### `type ProjectAdvisorsResponse` (struct)

```go
type ProjectAdvisorsResponse struct {
	// Lints corresponds to the "lints" API field.
	Lints []ProjectAdvisorsResponseLintsItem `json:"lints"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectAdvisorsResponse represents the V1ProjectAdvisorsResponse_Output payload in the Supabase Management API.

**Campos:**

- `Lints` (`[]ProjectAdvisorsResponseLintsItem`) — tag ``json:"lints"``: Lints corresponds to the "lints" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ProjectAdvisorsResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectAdvisorsResponse merged with any unknown fields preserved in Extra.

```go
func (x *ProjectAdvisorsResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectAdvisorsResponse while preserving unknown fields in Extra.

#### `type ProjectAdvisorsResponseLintsItem` (struct)

```go
type ProjectAdvisorsResponseLintsItem struct {
	// CacheKey corresponds to the "cache_key" API field.
	CacheKey string `json:"cache_key"`
	// Categories corresponds to the "categories" API field.
	Categories []string `json:"categories"`
	// Description corresponds to the "description" API field.
	Description string `json:"description"`
	// Detail corresponds to the "detail" API field.
	Detail string `json:"detail"`
	// Facing corresponds to the "facing" API field.
	Facing string `json:"facing"`
	// Level corresponds to the "level" API field.
	Level string `json:"level"`
	// Metadata corresponds to the "metadata" API field.
	Metadata *ProjectAdvisorsResponseLintsItemMetadata `json:"metadata,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// ObservedAt corresponds to the "observed_at" API field.
	ObservedAt string `json:"observed_at,omitempty"`
	// Remediation corresponds to the "remediation" API field.
	Remediation string `json:"remediation"`
	// Title corresponds to the "title" API field.
	Title string `json:"title"`
}
```

ProjectAdvisorsResponseLintsItem represents the ProjectAdvisorsResponse.lintsItem payload in the Supabase Management API.

**Campos:**

- `CacheKey` (`string`) — tag ``json:"cache_key"``: CacheKey corresponds to the "cache_key" API field.
- `Categories` (`[]string`) — tag ``json:"categories"``: Categories corresponds to the "categories" API field.
- `Description` (`string`) — tag ``json:"description"``: Description corresponds to the "description" API field.
- `Detail` (`string`) — tag ``json:"detail"``: Detail corresponds to the "detail" API field.
- `Facing` (`string`) — tag ``json:"facing"``: Facing corresponds to the "facing" API field.
- `Level` (`string`) — tag ``json:"level"``: Level corresponds to the "level" API field.
- `Metadata` (`*ProjectAdvisorsResponseLintsItemMetadata`) — tag ``json:"metadata,omitempty"``: Metadata corresponds to the "metadata" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `ObservedAt` (`string`) — tag ``json:"observed_at,omitempty"``: ObservedAt corresponds to the "observed_at" API field.
- `Remediation` (`string`) — tag ``json:"remediation"``: Remediation corresponds to the "remediation" API field.
- `Title` (`string`) — tag ``json:"title"``: Title corresponds to the "title" API field.

#### `type ProjectAdvisorsResponseLintsItemMetadata` (struct)

```go
type ProjectAdvisorsResponseLintsItemMetadata struct {
	// Entity corresponds to the "entity" API field.
	Entity string `json:"entity,omitempty"`
	// FkeyColumns corresponds to the "fkey_columns" API field.
	FkeyColumns []float64 `json:"fkey_columns,omitempty"`
	// FkeyName corresponds to the "fkey_name" API field.
	FkeyName string `json:"fkey_name,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Schema corresponds to the "schema" API field.
	Schema string `json:"schema,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
}
```

ProjectAdvisorsResponseLintsItemMetadata represents the ProjectAdvisorsResponseLintsItem.metadata payload in the Supabase Management API.

**Campos:**

- `Entity` (`string`) — tag ``json:"entity,omitempty"``: Entity corresponds to the "entity" API field.
- `FkeyColumns` (`[]float64`) — tag ``json:"fkey_columns,omitempty"``: FkeyColumns corresponds to the "fkey_columns" API field.
- `FkeyName` (`string`) — tag ``json:"fkey_name,omitempty"``: FkeyName corresponds to the "fkey_name" API field.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Schema` (`string`) — tag ``json:"schema,omitempty"``: Schema corresponds to the "schema" API field.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type corresponds to the "type" API field.

#### `type ProjectClaimTokenResponse` (struct)

```go
type ProjectClaimTokenResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// CreatedBy corresponds to the "created_by" API field.
	CreatedBy string `json:"created_by"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt string `json:"expires_at"`
	// TokenAlias corresponds to the "token_alias" API field.
	TokenAlias string `json:"token_alias"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectClaimTokenResponse represents the ProjectClaimTokenResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `CreatedBy` (`string`) — tag ``json:"created_by"``: CreatedBy corresponds to the "created_by" API field.
- `ExpiresAt` (`string`) — tag ``json:"expires_at"``: ExpiresAt corresponds to the "expires_at" API field.
- `TokenAlias` (`string`) — tag ``json:"token_alias"``: TokenAlias corresponds to the "token_alias" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ProjectClaimTokenResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectClaimTokenResponse merged with any unknown fields preserved in Extra.

```go
func (x *ProjectClaimTokenResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectClaimTokenResponse while preserving unknown fields in Extra.

#### `type ProjectOAUTHTokenBody` (struct)

```go
type ProjectOAUTHTokenBody struct {
	// Audience is when given, must equal the project ref in the path.
	Audience *string `json:"audience,omitempty"`
	// GrantType is must be urn:ietf:params:oauth:grant-type:token-exchange.
	GrantType *string `json:"grant_type,omitempty"`
	// RequestedTokenType is only urn:ietf:params:oauth:token-type:access_token is supported.
	RequestedTokenType *string `json:"requested_token_type,omitempty"`
	// SubjectToken is token to exchange. Beta - accepts Vercel Integrations OIDC tokens.
	SubjectToken Secret `json:"subject_token,omitzero"`
	// SubjectTokenType is accepted values depend on the issuer. Vercel Integrations uses urn:ietf:params:oauth:token-type:jwt.
	SubjectTokenType *string `json:"subject_token_type,omitempty"`
}
```

ProjectOAUTHTokenBody represents the ProjectOAuthTokenBody payload in the Supabase Management API.

**Campos:**

- `Audience` (`*string`) — tag ``json:"audience,omitempty"``: Audience is when given, must equal the project ref in the path.
- `GrantType` (`*string`) — tag ``json:"grant_type,omitempty"``: GrantType is must be urn:ietf:params:oauth:grant-type:token-exchange.
- `RequestedTokenType` (`*string`) — tag ``json:"requested_token_type,omitempty"``: RequestedTokenType is only urn:ietf:params:oauth:token-type:access_token is supported.
- `SubjectToken` (`Secret`) — tag ``json:"subject_token,omitzero"``: SubjectToken is token to exchange. Beta - accepts Vercel Integrations OIDC tokens.
- `SubjectTokenType` (`*string`) — tag ``json:"subject_token_type,omitempty"``: SubjectTokenType is accepted values depend on the issuer. Vercel Integrations uses urn:ietf:params:oauth:token-type:jwt.

#### `type ProjectOAUTHTokenResponse` (struct)

```go
type ProjectOAUTHTokenResponse struct {
	// AccessToken is jWT signed with the project key.
	AccessToken Secret `json:"access_token"`
	// ExpiresIn corresponds to the "expires_in" API field.
	ExpiresIn int64 `json:"expires_in"`
	// IssuedTokenType corresponds to the "issued_token_type" API field.
	IssuedTokenType string `json:"issued_token_type"`
	// TokenType corresponds to the "token_type" API field.
	TokenType string `json:"token_type"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectOAUTHTokenResponse represents the ProjectOAuthTokenResponse_Output payload in the Supabase Management API.

**Campos:**

- `AccessToken` (`Secret`) — tag ``json:"access_token"``: AccessToken is jWT signed with the project key.
- `ExpiresIn` (`int64`) — tag ``json:"expires_in"``: ExpiresIn corresponds to the "expires_in" API field.
- `IssuedTokenType` (`string`) — tag ``json:"issued_token_type"``: IssuedTokenType corresponds to the "issued_token_type" API field.
- `TokenType` (`string`) — tag ``json:"token_type"``: TokenType corresponds to the "token_type" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ProjectOAUTHTokenResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectOAUTHTokenResponse merged with any unknown fields preserved in Extra.

```go
func (x *ProjectOAUTHTokenResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectOAUTHTokenResponse while preserving unknown fields in Extra.

#### `type ProjectOption` (interface)

```go
type ProjectOption interface {
	// applyProject applies the option to cfg.
	applyProject(cfg *clientConfig) error
}
```

ProjectOption configures a [QueuesClient] or [FunctionsClient] created by
[NewQueuesClient], [NewQueuesClientFromEnv], [NewFunctionsClient], or
[NewFunctionsClientFromEnv].

**Construtores:**

```go
func WithAPIKey(key Secret) ProjectOption
```

- **Parâmetros:** `key Secret`
- **Retornos:** `ProjectOption`

WithAPIKey configures a [QueuesClient] or [FunctionsClient] with a Supabase
project API key (sb_secret_..., sb_publishable_..., or a legacy project key).
The key is sent exclusively in the "apikey" header and never in
"Authorization", matching the modern Supabase API key contract.

Account Personal Access Tokens (sbp_...) are rejected to prevent leaking
Management API credentials to project endpoints.

```go
func WithProjectURL(rawURL string) ProjectOption
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `ProjectOption`

WithProjectURL sets the Supabase project base URL for [QueuesClient] or
[FunctionsClient] (for example, "https://<ref>.supabase.co", a self-hosted
HTTPS URL, or "http://127.0.0.1:54321" for local development).

```go
func WithUserToken(jwt Secret) ProjectOption
```

- **Parâmetros:** `jwt Secret`
- **Retornos:** `ProjectOption`

WithUserToken configures a [QueuesClient] or [FunctionsClient] with a
Supabase Auth user JWT sent in the "Authorization: Bearer" header for
Row Level Security (RLS) evaluation. New-format project keys (sb_secret_ and
sb_publishable_) and Management PATs (sbp_) are rejected here; pass project
keys via [WithAPIKey].

#### `type ProjectRefResponse` (struct)

```go
type ProjectRefResponse struct {
	// ID corresponds to the "id" API field.
	ID int64 `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Ref corresponds to the "ref" API field.
	Ref string `json:"ref"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectRefResponse represents the V1ProjectRefResponse_Output payload in the Supabase Management API.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Ref` (`string`) — tag ``json:"ref"``: Ref corresponds to the "ref" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ProjectRefResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectRefResponse merged with any unknown fields preserved in Extra.

```go
func (x *ProjectRefResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectRefResponse while preserving unknown fields in Extra.

#### `type ProjectResponse` (struct)

```go
type ProjectResponse struct {
	// CreatedAt is creation timestamp.
	CreatedAt string `json:"created_at"`
	// ID is deprecated: Use `ref` instead.
	ID string `json:"id"`
	// Name is name of your project.
	Name string `json:"name"`
	// OrganizationID is deprecated: Use `organization_slug` instead.
	OrganizationID string `json:"organization_id"`
	// OrganizationSlug is organization slug.
	OrganizationSlug string `json:"organization_slug"`
	// Ref is project ref.
	Ref string `json:"ref"`
	// Region is region of your project.
	Region string `json:"region"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectResponse represents the V1ProjectResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt is creation timestamp.
- `ID` (`string`) — tag ``json:"id"``: ID is deprecated: Use `ref` instead.
- `Name` (`string`) — tag ``json:"name"``: Name is name of your project.
- `OrganizationID` (`string`) — tag ``json:"organization_id"``: OrganizationID is deprecated: Use `organization_slug` instead.
- `OrganizationSlug` (`string`) — tag ``json:"organization_slug"``: OrganizationSlug is organization slug.
- `Ref` (`string`) — tag ``json:"ref"``: Ref is project ref.
- `Region` (`string`) — tag ``json:"region"``: Region is region of your project.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ProjectResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectResponse merged with any unknown fields preserved in Extra.

```go
func (x *ProjectResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectResponse while preserving unknown fields in Extra.

#### `type ProjectUpgradeEligibilityResponse` (struct)

```go
type ProjectUpgradeEligibilityResponse struct {
	// CurrentAppVersion corresponds to the "current_app_version" API field.
	CurrentAppVersion string `json:"current_app_version"`
	// CurrentAppVersionReleaseChannel corresponds to the "current_app_version_release_channel" API field.
	CurrentAppVersionReleaseChannel string `json:"current_app_version_release_channel"`
	// DurationEstimateHours corresponds to the "duration_estimate_hours" API field.
	DurationEstimateHours float64 `json:"duration_estimate_hours"`
	// Eligible corresponds to the "eligible" API field.
	Eligible bool `json:"eligible"`
	// LatestAppVersion corresponds to the "latest_app_version" API field.
	LatestAppVersion string `json:"latest_app_version"`
	// LegacyAuthCustomRoles corresponds to the "legacy_auth_custom_roles" API field.
	LegacyAuthCustomRoles []string `json:"legacy_auth_custom_roles"`
	// ObjectsToBeDropped is use validation_errors instead.
	ObjectsToBeDropped []string `json:"objects_to_be_dropped"`
	// TargetUpgradeVersions corresponds to the "target_upgrade_versions" API field.
	TargetUpgradeVersions []ProjectUpgradeEligibilityResponseTargetUpgradeVersionsItem `json:"target_upgrade_versions"`
	// UnsupportedExtensions is use validation_errors instead.
	UnsupportedExtensions []string `json:"unsupported_extensions"`
	// UserDefinedObjectsInInternalSchemas is use validation_errors instead.
	UserDefinedObjectsInInternalSchemas []string `json:"user_defined_objects_in_internal_schemas"`
	// ValidationErrors corresponds to the "validation_errors" API field.
	ValidationErrors []ProjectUpgradeEligibilityResponseValidationErrorsItem `json:"validation_errors"`
	// Warnings corresponds to the "warnings" API field.
	Warnings []ProjectUpgradeEligibilityResponseWarningsItem `json:"warnings"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectUpgradeEligibilityResponse represents the ProjectUpgradeEligibilityResponse_Output payload in the Supabase Management API.

**Campos:**

- `CurrentAppVersion` (`string`) — tag ``json:"current_app_version"``: CurrentAppVersion corresponds to the "current_app_version" API field.
- `CurrentAppVersionReleaseChannel` (`string`) — tag ``json:"current_app_version_release_channel"``: CurrentAppVersionReleaseChannel corresponds to the "current_app_version_release_channel" API field.
- `DurationEstimateHours` (`float64`) — tag ``json:"duration_estimate_hours"``: DurationEstimateHours corresponds to the "duration_estimate_hours" API field.
- `Eligible` (`bool`) — tag ``json:"eligible"``: Eligible corresponds to the "eligible" API field.
- `LatestAppVersion` (`string`) — tag ``json:"latest_app_version"``: LatestAppVersion corresponds to the "latest_app_version" API field.
- `LegacyAuthCustomRoles` (`[]string`) — tag ``json:"legacy_auth_custom_roles"``: LegacyAuthCustomRoles corresponds to the "legacy_auth_custom_roles" API field.
- `ObjectsToBeDropped` (`[]string`) — tag ``json:"objects_to_be_dropped"``: ObjectsToBeDropped is use validation_errors instead.
- `TargetUpgradeVersions` (`[]ProjectUpgradeEligibilityResponseTargetUpgradeVersionsItem`) — tag ``json:"target_upgrade_versions"``: TargetUpgradeVersions corresponds to the "target_upgrade_versions" API field.
- `UnsupportedExtensions` (`[]string`) — tag ``json:"unsupported_extensions"``: UnsupportedExtensions is use validation_errors instead.
- `UserDefinedObjectsInInternalSchemas` (`[]string`) — tag ``json:"user_defined_objects_in_internal_schemas"``: UserDefinedObjectsInInternalSchemas is use validation_errors instead.
- `ValidationErrors` (`[]ProjectUpgradeEligibilityResponseValidationErrorsItem`) — tag ``json:"validation_errors"``: ValidationErrors corresponds to the "validation_errors" API field.
- `Warnings` (`[]ProjectUpgradeEligibilityResponseWarningsItem`) — tag ``json:"warnings"``: Warnings corresponds to the "warnings" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ProjectUpgradeEligibilityResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectUpgradeEligibilityResponse merged with any unknown fields preserved in Extra.

```go
func (x *ProjectUpgradeEligibilityResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectUpgradeEligibilityResponse while preserving unknown fields in Extra.

#### `type ProjectUpgradeEligibilityResponseTargetUpgradeVersionsItem` (struct)

```go
type ProjectUpgradeEligibilityResponseTargetUpgradeVersionsItem struct {
	// AppVersion corresponds to the "app_version" API field.
	AppVersion string `json:"app_version"`
	// PostgresVersion corresponds to the "postgres_version" API field.
	PostgresVersion string `json:"postgres_version"`
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel string `json:"release_channel"`
}
```

ProjectUpgradeEligibilityResponseTargetUpgradeVersionsItem represents the ProjectUpgradeEligibilityResponse.target_upgrade_versionsItem payload in the Supabase Management API.

**Campos:**

- `AppVersion` (`string`) — tag ``json:"app_version"``: AppVersion corresponds to the "app_version" API field.
- `PostgresVersion` (`string`) — tag ``json:"postgres_version"``: PostgresVersion corresponds to the "postgres_version" API field.
- `ReleaseChannel` (`string`) — tag ``json:"release_channel"``: ReleaseChannel corresponds to the "release_channel" API field.

#### `type ProjectUpgradeEligibilityResponseValidationErrorsItem` (struct)

```go
type ProjectUpgradeEligibilityResponseValidationErrorsItem struct {
	// Dependents corresponds to the "dependents" API field.
	Dependents []string `json:"dependents,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
	// IndexName corresponds to the "index_name" API field.
	IndexName string `json:"index_name,omitempty"`
	// SchemaName corresponds to the "schema_name" API field.
	SchemaName string `json:"schema_name,omitempty"`
	// TableName corresponds to the "table_name" API field.
	TableName string `json:"table_name,omitempty"`
	// FunctionName corresponds to the "function_name" API field.
	FunctionName string `json:"function_name,omitempty"`
	// LangName corresponds to the "lang_name" API field.
	LangName string `json:"lang_name,omitempty"`
	// ExtensionName corresponds to the "extension_name" API field.
	ExtensionName string `json:"extension_name,omitempty"`
	// FdwHandlerName corresponds to the "fdw_handler_name" API field.
	FdwHandlerName string `json:"fdw_handler_name,omitempty"`
	// FdwName corresponds to the "fdw_name" API field.
	FdwName string `json:"fdw_name,omitempty"`
	// SequenceName corresponds to the "sequence_name" API field.
	SequenceName string `json:"sequence_name,omitempty"`
	// ObjName corresponds to the "obj_name" API field.
	ObjName string `json:"obj_name,omitempty"`
	// ObjType corresponds to the "obj_type" API field.
	ObjType json.RawMessage `json:"obj_type,omitempty"`
	// SlotName corresponds to the "slot_name" API field.
	SlotName string `json:"slot_name,omitempty"`
	// ColumnName corresponds to the "column_name" API field.
	ColumnName string `json:"column_name,omitempty"`
	// TypeName corresponds to the "type_name" API field.
	TypeName string `json:"type_name,omitempty"`
}
```

ProjectUpgradeEligibilityResponseValidationErrorsItem represents the ProjectUpgradeEligibilityResponse.validation_errorsItem payload in the Supabase Management API.

**Campos:**

- `Dependents` (`[]string`) — tag ``json:"dependents,omitempty"``: Dependents corresponds to the "dependents" API field.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type corresponds to the "type" API field.
- `IndexName` (`string`) — tag ``json:"index_name,omitempty"``: IndexName corresponds to the "index_name" API field.
- `SchemaName` (`string`) — tag ``json:"schema_name,omitempty"``: SchemaName corresponds to the "schema_name" API field.
- `TableName` (`string`) — tag ``json:"table_name,omitempty"``: TableName corresponds to the "table_name" API field.
- `FunctionName` (`string`) — tag ``json:"function_name,omitempty"``: FunctionName corresponds to the "function_name" API field.
- `LangName` (`string`) — tag ``json:"lang_name,omitempty"``: LangName corresponds to the "lang_name" API field.
- `ExtensionName` (`string`) — tag ``json:"extension_name,omitempty"``: ExtensionName corresponds to the "extension_name" API field.
- `FdwHandlerName` (`string`) — tag ``json:"fdw_handler_name,omitempty"``: FdwHandlerName corresponds to the "fdw_handler_name" API field.
- `FdwName` (`string`) — tag ``json:"fdw_name,omitempty"``: FdwName corresponds to the "fdw_name" API field.
- `SequenceName` (`string`) — tag ``json:"sequence_name,omitempty"``: SequenceName corresponds to the "sequence_name" API field.
- `ObjName` (`string`) — tag ``json:"obj_name,omitempty"``: ObjName corresponds to the "obj_name" API field.
- `ObjType` (`json.RawMessage`) — tag ``json:"obj_type,omitempty"``: ObjType corresponds to the "obj_type" API field.
- `SlotName` (`string`) — tag ``json:"slot_name,omitempty"``: SlotName corresponds to the "slot_name" API field.
- `ColumnName` (`string`) — tag ``json:"column_name,omitempty"``: ColumnName corresponds to the "column_name" API field.
- `TypeName` (`string`) — tag ``json:"type_name,omitempty"``: TypeName corresponds to the "type_name" API field.

#### `type ProjectUpgradeEligibilityResponseWarningsItem` (struct)

```go
type ProjectUpgradeEligibilityResponseWarningsItem struct {
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
}
```

ProjectUpgradeEligibilityResponseWarningsItem represents the ProjectUpgradeEligibilityResponse.warningsItem payload in the Supabase Management API.

**Campos:**

- `Type` (`string`) — tag ``json:"type,omitempty"``: Type corresponds to the "type" API field.

#### `type ProjectUpgradeInitiateResponse` (struct)

```go
type ProjectUpgradeInitiateResponse struct {
	// TrackingID corresponds to the "tracking_id" API field.
	TrackingID string `json:"tracking_id"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectUpgradeInitiateResponse represents the ProjectUpgradeInitiateResponse_Output payload in the Supabase Management API.

**Campos:**

- `TrackingID` (`string`) — tag ``json:"tracking_id"``: TrackingID corresponds to the "tracking_id" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ProjectUpgradeInitiateResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectUpgradeInitiateResponse merged with any unknown fields preserved in Extra.

```go
func (x *ProjectUpgradeInitiateResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectUpgradeInitiateResponse while preserving unknown fields in Extra.

#### `type ProjectWithDatabaseResponse` (struct)

```go
type ProjectWithDatabaseResponse struct {
	// CreatedAt is creation timestamp.
	CreatedAt string `json:"created_at"`
	// Database corresponds to the "database" API field.
	Database ProjectWithDatabaseResponseDatabase `json:"database"`
	// ID is deprecated: Use `ref` instead.
	ID string `json:"id"`
	// Name is name of your project.
	Name string `json:"name"`
	// OrganizationID is deprecated: Use `organization_slug` instead.
	OrganizationID string `json:"organization_id"`
	// OrganizationSlug is organization slug.
	OrganizationSlug string `json:"organization_slug"`
	// Ref is project ref.
	Ref string `json:"ref"`
	// Region is region of your project.
	Region string `json:"region"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ProjectWithDatabaseResponse represents the V1ProjectWithDatabaseResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt is creation timestamp.
- `Database` (`ProjectWithDatabaseResponseDatabase`) — tag ``json:"database"``: Database corresponds to the "database" API field.
- `ID` (`string`) — tag ``json:"id"``: ID is deprecated: Use `ref` instead.
- `Name` (`string`) — tag ``json:"name"``: Name is name of your project.
- `OrganizationID` (`string`) — tag ``json:"organization_id"``: OrganizationID is deprecated: Use `organization_slug` instead.
- `OrganizationSlug` (`string`) — tag ``json:"organization_slug"``: OrganizationSlug is organization slug.
- `Ref` (`string`) — tag ``json:"ref"``: Ref is project ref.
- `Region` (`string`) — tag ``json:"region"``: Region is region of your project.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ProjectWithDatabaseResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ProjectWithDatabaseResponse merged with any unknown fields preserved in Extra.

```go
func (x *ProjectWithDatabaseResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ProjectWithDatabaseResponse while preserving unknown fields in Extra.

#### `type ProjectWithDatabaseResponseDatabase` (struct)

```go
type ProjectWithDatabaseResponseDatabase struct {
	// Host is database host.
	Host string `json:"host"`
	// PostgresEngine is database engine.
	PostgresEngine string `json:"postgres_engine"`
	// ReleaseChannel is release channel.
	ReleaseChannel string `json:"release_channel"`
	// Version is database version.
	Version string `json:"version"`
}
```

ProjectWithDatabaseResponseDatabase represents the ProjectWithDatabaseResponse.database payload in the Supabase Management API.

**Campos:**

- `Host` (`string`) — tag ``json:"host"``: Host is database host.
- `PostgresEngine` (`string`) — tag ``json:"postgres_engine"``: PostgresEngine is database engine.
- `ReleaseChannel` (`string`) — tag ``json:"release_channel"``: ReleaseChannel is release channel.
- `Version` (`string`) — tag ``json:"version"``: Version is database version.

#### `type ProjectsGetAvailableRegionsParams` (struct)

```go
type ProjectsGetAvailableRegionsParams struct {
	// OrganizationSlug sets the "organization_slug" query parameter: Slug of your organization.
	OrganizationSlug string
	// Continent code to determine regional recommendations: NA (North America), SA (South America), EU (Europe), AF (Africa), AS (Asia), OC (Oceania), AN (Antarctica).
	Continent string
	// DesiredInstanceSize sets the "desired_instance_size" query parameter: Desired instance size. Omit this field to always default to the smallest possible size.
	DesiredInstanceSize string
}
```

ProjectsGetAvailableRegionsParams holds query parameters for [ProjectsService.GetAvailableRegions].

**Campos:**

- `OrganizationSlug` (`string`): OrganizationSlug sets the "organization_slug" query parameter: Slug of your organization.
- `Continent` (`string`): Continent code to determine regional recommendations: NA (North America), SA (South America), EU (Europe), AF (Africa), AS (Asia), OC (Oceania), AN (Antarctica).
- `DesiredInstanceSize` (`string`): DesiredInstanceSize sets the "desired_instance_size" query parameter: Desired instance size. Omit this field to always default to the smallest possible size.

#### `type ProjectsGetPostgresUpgradeStatusParams` (struct)

```go
type ProjectsGetPostgresUpgradeStatusParams struct {
	// TrackingID sets the "tracking_id" query parameter.
	TrackingID string
}
```

ProjectsGetPostgresUpgradeStatusParams holds query parameters for [ProjectsService.GetPostgresUpgradeStatus].

**Campos:**

- `TrackingID` (`string`): TrackingID sets the "tracking_id" query parameter.

#### `type ProjectsGetProjectsByOrganizationParams` (struct)

```go
type ProjectsGetProjectsByOrganizationParams struct {
	// Offset sets the "offset" query parameter: Number of projects to skip.
	Offset *int64
	// Limit sets the "limit" query parameter: Number of projects to return per page.
	Limit *int64
	// Search projects by name.
	Search string
	// Sort order for projects.
	Sort string
	// Statuses sets the "statuses" query parameter: A comma-separated list of project statuses to filter by. The following values are supported: `ACTIVE_HEALTHY`, `INACTIVE`.
	Statuses string
}
```

ProjectsGetProjectsByOrganizationParams holds query parameters for [ProjectsService.GetProjectsByOrganization].

**Campos:**

- `Offset` (`*int64`): Offset sets the "offset" query parameter: Number of projects to skip.
- `Limit` (`*int64`): Limit sets the "limit" query parameter: Number of projects to return per page.
- `Search` (`string`): Search projects by name.
- `Sort` (`string`): Sort order for projects.
- `Statuses` (`string`): Statuses sets the "statuses" query parameter: A comma-separated list of project statuses to filter by. The following values are supported: `ACTIVE_HEALTHY`, `INACTIVE`.

#### `type ProjectsGetServicesHealthParams` (struct)

```go
type ProjectsGetServicesHealthParams struct {
	// Services sets the "services" query parameter: Comma-separated list of enums or array of enums.
	Services string
	// TimeoutMs sets the "timeout_ms" query parameter.
	TimeoutMs *int64
}
```

ProjectsGetServicesHealthParams holds query parameters for [ProjectsService.GetServicesHealth].

**Campos:**

- `Services` (`string`): Services sets the "services" query parameter: Comma-separated list of enums or array of enums.
- `TimeoutMs` (`*int64`): TimeoutMs sets the "timeout_ms" query parameter.

#### `type ProjectsService` (struct)

```go
type ProjectsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

ProjectsService provides Projects operations on the Supabase Management API.

**Métodos:**

```go
func (s *ProjectsService) CancelProjectRestoration(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

CancelProjectRestoration calls POST /v1/projects/{ref}/restore/cancel: Cancels the given project restoration.

```go
func (s *ProjectsService) CreateProject(ctx context.Context, body CreateProjectBody) (*ProjectResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `body CreateProjectBody`
- **Retornos:** `*ProjectResponse`, `*Response`, `error`

CreateProject calls POST /v1/projects: Create a project.

```go
func (s *ProjectsService) CreateProjectClaimToken(ctx context.Context, ref string) (*CreateProjectClaimTokenResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*CreateProjectClaimTokenResponse`, `*Response`, `error`

CreateProjectClaimToken calls POST /v1/projects/{ref}/claim-token: Creates project claim token.

```go
func (s *ProjectsService) DeleteNetworkBans(ctx context.Context, ref string, body RemoveNetworkBanRequest) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body RemoveNetworkBanRequest`
- **Retornos:** `*Response`, `error`

DeleteNetworkBans calls DELETE /v1/projects/{ref}/network-bans: Remove network bans..

```go
func (s *ProjectsService) DeleteProject(ctx context.Context, ref string) (*ProjectRefResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*ProjectRefResponse`, `*Response`, `error`

DeleteProject calls DELETE /v1/projects/{ref}: Deletes the given project.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *ProjectsService) DeleteProjectClaimToken(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

DeleteProjectClaimToken calls DELETE /v1/projects/{ref}/claim-token: Revokes project claim token.

```go
func (s *ProjectsService) GetAvailableRegions(ctx context.Context, params *ProjectsGetAvailableRegionsParams) (*RegionsInfoV1, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `params *ProjectsGetAvailableRegionsParams`
- **Retornos:** `*RegionsInfoV1`, `*Response`, `error`

GetAvailableRegions calls GET /v1/projects/available-regions: Gets the list of available regions that can be used for a new project.

```go
func (s *ProjectsService) GetDatabaseDisk(ctx context.Context, ref string) (*DiskResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*DiskResponse`, `*Response`, `error`

GetDatabaseDisk calls GET /v1/projects/{ref}/config/disk: Get database disk attributes.

```go
func (s *ProjectsService) GetDiskUtilization(ctx context.Context, ref string) (*DiskUtilMetricsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*DiskUtilMetricsResponse`, `*Response`, `error`

GetDiskUtilization calls GET /v1/projects/{ref}/config/disk/util: Get disk utilization.

```go
func (s *ProjectsService) GetNetworkRestrictions(ctx context.Context, ref string) (*NetworkRestrictionsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*NetworkRestrictionsResponse`, `*Response`, `error`

GetNetworkRestrictions calls GET /v1/projects/{ref}/network-restrictions: Gets project's network restrictions.

```go
func (s *ProjectsService) GetPostgresUpgradeEligibility(ctx context.Context, ref string) (*ProjectUpgradeEligibilityResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*ProjectUpgradeEligibilityResponse`, `*Response`, `error`

GetPostgresUpgradeEligibility calls GET /v1/projects/{ref}/upgrade/eligibility: Returns the project's eligibility for upgrades.

```go
func (s *ProjectsService) GetPostgresUpgradeStatus(ctx context.Context, ref string, params *ProjectsGetPostgresUpgradeStatusParams) (*DatabaseUpgradeStatusResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *ProjectsGetPostgresUpgradeStatusParams`
- **Retornos:** `*DatabaseUpgradeStatusResponse`, `*Response`, `error`

GetPostgresUpgradeStatus calls GET /v1/projects/{ref}/upgrade/status: Gets the latest status of the project's upgrade.

```go
func (s *ProjectsService) GetProject(ctx context.Context, ref string) (*ProjectWithDatabaseResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*ProjectWithDatabaseResponse`, `*Response`, `error`

GetProject calls GET /v1/projects/{ref}: Gets a specific project that belongs to the authenticated user.

```go
func (s *ProjectsService) GetProjectClaimToken(ctx context.Context, ref string) (*ProjectClaimTokenResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*ProjectClaimTokenResponse`, `*Response`, `error`

GetProjectClaimToken calls GET /v1/projects/{ref}/claim-token: Gets project claim token.

```go
func (s *ProjectsService) GetProjectDiskAutoscaleConfig(ctx context.Context, ref string) (*DiskAutoscaleConfig, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*DiskAutoscaleConfig`, `*Response`, `error`

GetProjectDiskAutoscaleConfig calls GET /v1/projects/{ref}/config/disk/autoscale: Gets project disk autoscale config.

```go
func (s *ProjectsService) GetProjectsByOrganization(ctx context.Context, slug string, params *ProjectsGetProjectsByOrganizationParams) (*OrganizationProjectsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`, `params *ProjectsGetProjectsByOrganizationParams`
- **Retornos:** `*OrganizationProjectsResponse`, `*Response`, `error`

GetProjectsByOrganization calls GET /v1/organizations/{slug}/projects: Gets all projects for the given organization.

```go
func (s *ProjectsService) GetServicesHealth(ctx context.Context, ref string, params *ProjectsGetServicesHealthParams) ([]ServiceHealthResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *ProjectsGetServicesHealthParams`
- **Retornos:** `[]ServiceHealthResponse`, `*Response`, `error`

GetServicesHealth calls GET /v1/projects/{ref}/health: Gets project's service health status.

```go
func (s *ProjectsService) ListAvailableRestoreVersions(ctx context.Context, ref string) (*GetProjectAvailableRestoreVersionsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*GetProjectAvailableRestoreVersionsResponse`, `*Response`, `error`

ListAvailableRestoreVersions calls GET /v1/projects/{ref}/restore: Lists available restore versions for the given project.

```go
func (s *ProjectsService) ListNetworkBans(ctx context.Context, ref string) (*NetworkBanResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*NetworkBanResponse`, `*Response`, `error`

ListNetworkBans calls POST /v1/projects/{ref}/network-bans/retrieve: Gets project's network bans.

```go
func (s *ProjectsService) ListNetworkBansEnriched(ctx context.Context, ref string) (*NetworkBanResponseEnriched, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*NetworkBanResponseEnriched`, `*Response`, `error`

ListNetworkBansEnriched calls POST /v1/projects/{ref}/network-bans/retrieve/enriched: Gets project's network bans with additional information about which databases they affect.

```go
func (s *ProjectsService) ListProjects(ctx context.Context) ([]ProjectWithDatabaseResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]ProjectWithDatabaseResponse`, `*Response`, `error`

ListProjects calls GET /v1/projects: List all projects.

```go
func (s *ProjectsService) ModifyDatabaseDisk(ctx context.Context, ref string, body DiskRequestBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body DiskRequestBody`
- **Retornos:** `*Response`, `error`

ModifyDatabaseDisk calls POST /v1/projects/{ref}/config/disk: Modify database disk.

```go
func (s *ProjectsService) PatchNetworkRestrictions(ctx context.Context, ref string, body NetworkRestrictionsPatchRequest) (*NetworkRestrictionsV2Response, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body NetworkRestrictionsPatchRequest`
- **Retornos:** `*NetworkRestrictionsV2Response`, `*Response`, `error`

PatchNetworkRestrictions calls PATCH /v1/projects/{ref}/network-restrictions: Updates project's network restrictions by adding or removing CIDRs.

```go
func (s *ProjectsService) PauseProject(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

PauseProject calls POST /v1/projects/{ref}/pause: Pauses the given project.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *ProjectsService) RestartProject(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

RestartProject calls POST /v1/projects/{ref}/restart: Restarts the given project.

```go
func (s *ProjectsService) RestoreProject(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

RestoreProject calls POST /v1/projects/{ref}/restore: Restores the given project.

```go
func (s *ProjectsService) ReviewNetworkRestrictions(ctx context.Context, ref string, body NetworkRestrictionsReviewRequest) (*NetworkRestrictionsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body NetworkRestrictionsReviewRequest`
- **Retornos:** `*NetworkRestrictionsResponse`, `*Response`, `error`

ReviewNetworkRestrictions calls POST /v1/projects/{ref}/network-restrictions/review: Applies or rejects the change in review in a project's network restrictions.

```go
func (s *ProjectsService) UpdateNetworkRestrictions(ctx context.Context, ref string, body NetworkRestrictionsRequest) (*NetworkRestrictionsResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body NetworkRestrictionsRequest`
- **Retornos:** `*NetworkRestrictionsResponse`, `*Response`, `error`

UpdateNetworkRestrictions calls POST /v1/projects/{ref}/network-restrictions/apply: Updates project's network restrictions.

```go
func (s *ProjectsService) UpdateProject(ctx context.Context, ref string, body UpdateProjectBody) (*ProjectRefResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdateProjectBody`
- **Retornos:** `*ProjectRefResponse`, `*Response`, `error`

UpdateProject calls PATCH /v1/projects/{ref}: Updates the given project.

```go
func (s *ProjectsService) UpgradePostgresVersion(ctx context.Context, ref string, body UpgradeDatabaseBody) (*ProjectUpgradeInitiateResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpgradeDatabaseBody`
- **Retornos:** `*ProjectUpgradeInitiateResponse`, `*Response`, `error`

UpgradePostgresVersion calls POST /v1/projects/{ref}/upgrade: Upgrades the project's Postgres version.

#### `type QueueMessage` (struct)

```go
type QueueMessage[T any] struct {
	// MsgID is the unique monotonically increasing message identifier.
	MsgID int64 `json:"msg_id"`
	// ReadCt is the number of times this message has been read.
	ReadCt int64 `json:"read_ct"`
	// EnqueuedAt is the timestamp when the message was enqueued.
	EnqueuedAt time.Time `json:"enqueued_at"`
	// VT is the visibility timeout timestamp until which the message is hidden
	// from other consumers.
	VT time.Time `json:"vt"`
	// Message is the typed JSON payload stored in the queue.
	Message T `json:"message"`
	// Extra preserves unknown JSON fields returned by PostgREST across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

QueueMessage represents a message returned by pgmq_public.read or
pgmq_public.pop, with its payload decoded into T.

Consumers must be prepared for duplicate delivery (at-least-once semantics)
when using [ReadQueueMessages] or [QueuesClient.Read]: if processing takes
longer than the visibility timeout (VT), the message becomes visible again
and ReadCt increments on the next read.

**Campos:**

- `MsgID` (`int64`) — tag ``json:"msg_id"``: MsgID is the unique monotonically increasing message identifier.
- `ReadCt` (`int64`) — tag ``json:"read_ct"``: ReadCt is the number of times this message has been read.
- `EnqueuedAt` (`time.Time`) — tag ``json:"enqueued_at"``: EnqueuedAt is the timestamp when the message was enqueued.
- `VT` (`time.Time`) — tag ``json:"vt"``: VT is the visibility timeout timestamp until which the message is hidden
- `Message` (`T`) — tag ``json:"message"``: Message is the typed JSON payload stored in the queue.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by PostgREST across round-trips.

**Métodos:**

```go
func (m QueueMessage[T]) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes QueueMessage merged with any unknown fields in Extra.

```go
func (m *QueueMessage[T]) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes QueueMessage while preserving unknown fields in Extra.

#### `type QueuesClient` (struct)

```go
type QueuesClient struct {
	// tr is the isolated HTTP transport for project queue RPC calls.
	tr *transport
}
```

QueuesClient is a safe-for-concurrent-use client for Supabase Queues exposed
via PostgREST in the pgmq_public schema (/rest/v1/rpc/*). It works against
both Supabase Cloud project URLs (https://<ref>.supabase.co) and self-hosted
instances.

QueuesClient authenticates exclusively with a project API key sent in the
"apikey" header (and an optional user JWT in "Authorization: Bearer"). It
never accepts Management API Personal Access Tokens.

**Construtores:**

```go
func NewQueuesClient(opts ...ProjectOption) (*QueuesClient, error)
```

- **Parâmetros:** `opts ...ProjectOption`
- **Retornos:** `*QueuesClient`, `error`

NewQueuesClient constructs a new [QueuesClient]. Both a project base URL
([WithProjectURL] or [WithBaseURL]) and a project API key ([WithAPIKey]) are
required.

```go
func NewQueuesClientFromEnv(opts ...ProjectOption) (*QueuesClient, error)
```

- **Parâmetros:** `opts ...ProjectOption`
- **Retornos:** `*QueuesClient`, `error`

NewQueuesClientFromEnv constructs a [QueuesClient] from
SUPABASE_PROJECT_URL, SUPABASE_API_KEY, SUPABASE_USER_TOKEN, and
SUPABASE_TIMEOUT. Explicit options in opts take precedence over environment
variables.

**Métodos:**

```go
func (q *QueuesClient) Archive(ctx context.Context, queueName string, messageID int64) (bool, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `queueName string`, `messageID int64`
- **Retornos:** `bool`, `*Response`, `error`

Archive moves messageID from queueName into its archive table via
POST /rest/v1/rpc/archive and reports whether a message was archived.

Archive is a write operation and is never retried automatically.

```go
func (q *QueuesClient) Delete(ctx context.Context, queueName string, messageID int64) (bool, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `queueName string`, `messageID int64`
- **Retornos:** `bool`, `*Response`, `error`

Delete permanently deletes messageID from queueName via
POST /rest/v1/rpc/delete and reports whether a message was deleted.

Warning: Delete permanently removes the message and is never retried
automatically.

```go
func (q *QueuesClient) Pop(ctx context.Context, queueName string) (*QueueMessage[json.RawMessage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `queueName string`
- **Retornos:** `*QueueMessage[json.RawMessage]`, `*Response`, `error`

Pop reads and immediately deletes the next available message from queueName
via POST /rest/v1/rpc/pop (at-most-once delivery). It returns (nil, resp, nil)
when the queue is empty.

Warning: Pop permanently removes the message on read and is never retried
automatically.

```go
func (q *QueuesClient) Read(ctx context.Context, queueName string, vtSeconds int, qty int) ([]QueueMessage[json.RawMessage], *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `queueName string`, `vtSeconds int`, `qty int`
- **Retornos:** `[]QueueMessage[json.RawMessage]`, `*Response`, `error`

Read reads up to qty messages from queueName via POST /rest/v1/rpc/read and
hides them from other consumers for vtSeconds seconds (visibility timeout).

Read is never retried automatically because each call mutates queue state by
hiding returned messages and incrementing read_ct.

```go
func (q *QueuesClient) Send(ctx context.Context, queueName string, message any, sleepSeconds int) (int64, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `queueName string`, `message any`, `sleepSeconds int`
- **Retornos:** `int64`, `*Response`, `error`

Send enqueues a single message into queueName via POST /rest/v1/rpc/send and
returns the assigned message ID. sleepSeconds delays visibility before the
message can be read (0 makes it immediately visible).

Send is never retried automatically after failure because retrying could
enqueue duplicate messages.

```go
func (q *QueuesClient) SendBatch(ctx context.Context, queueName string, messages []any, sleepSeconds int) ([]int64, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `queueName string`, `messages []any`, `sleepSeconds int`
- **Retornos:** `[]int64`, `*Response`, `error`

SendBatch enqueues multiple messages into queueName via
POST /rest/v1/rpc/send_batch and returns their assigned message IDs.

SendBatch is never retried automatically after failure because retrying
could enqueue duplicate messages.

#### `type RateLimit` (struct)

```go
type RateLimit struct {
	// Limit is the maximum number of requests permitted in the current window
	// (RateLimit-Limit or X-RateLimit-Limit).
	Limit int
	// Remaining is the number of requests left in the current window
	// (RateLimit-Remaining or X-RateLimit-Remaining).
	Remaining int
	// Reset is the duration until the current rate limit window resets
	// (RateLimit-Reset or X-RateLimit-Reset, in seconds).
	Reset time.Duration
	// Present reports whether at least one valid rate limit header was
	// included in the response.
	Present bool
}
```

RateLimit holds quota metadata parsed from standard RateLimit-* or Supabase
X-RateLimit-* HTTP response headers.

**Campos:**

- `Limit` (`int`): Limit is the maximum number of requests permitted in the current window
- `Remaining` (`int`): Remaining is the number of requests left in the current window
- `Reset` (`time.Duration`): Reset is the duration until the current rate limit window resets
- `Present` (`bool`): Present reports whether at least one valid rate limit header was

#### `type ReadOnlyQueryBody` (struct)

```go
type ReadOnlyQueryBody struct {
	// DisableStatementTimeout is disable statement timeout for the query. Role-based or global timeout still apply https://supabase.com/docs/guides/database/postgres/timeouts.
	DisableStatementTimeout *bool `json:"disable_statement_timeout,omitempty"`
	// Parameters corresponds to the "parameters" API field.
	Parameters []json.RawMessage `json:"parameters,omitempty"`
	// Query corresponds to the "query" API field.
	Query string `json:"query"`
}
```

ReadOnlyQueryBody represents the V1ReadOnlyQueryBody payload in the Supabase Management API.

**Campos:**

- `DisableStatementTimeout` (`*bool`) — tag ``json:"disable_statement_timeout,omitempty"``: DisableStatementTimeout is disable statement timeout for the query. Role-based or global timeout still apply https://supabase.com/docs/guides/database/postgres/timeouts.
- `Parameters` (`[]json.RawMessage`) — tag ``json:"parameters,omitempty"``: Parameters corresponds to the "parameters" API field.
- `Query` (`string`) — tag ``json:"query"``: Query corresponds to the "query" API field.

#### `type ReadOnlyStatusResponse` (struct)

```go
type ReadOnlyStatusResponse struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// OverrideActiveUntil corresponds to the "override_active_until" API field.
	OverrideActiveUntil string `json:"override_active_until"`
	// OverrideEnabled corresponds to the "override_enabled" API field.
	OverrideEnabled bool `json:"override_enabled"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ReadOnlyStatusResponse represents the ReadOnlyStatusResponse_Output payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.
- `OverrideActiveUntil` (`string`) — tag ``json:"override_active_until"``: OverrideActiveUntil corresponds to the "override_active_until" API field.
- `OverrideEnabled` (`bool`) — tag ``json:"override_enabled"``: OverrideEnabled corresponds to the "override_enabled" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ReadOnlyStatusResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ReadOnlyStatusResponse merged with any unknown fields preserved in Extra.

```go
func (x *ReadOnlyStatusResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ReadOnlyStatusResponse while preserving unknown fields in Extra.

#### `type RealtimeConfigResponse` (struct)

```go
type RealtimeConfigResponse struct {
	// AdminSuspendedAt is if set, the Realtime service has been suspended by an admin.
	AdminSuspendedAt string `json:"admin_suspended_at,omitempty"`
	// ConnectionPool is sets connection pool size for Realtime Authorization.
	ConnectionPool int64 `json:"connection_pool,omitempty"`
	// MaxBytesPerSecond is sets maximum number of bytes per second rate per channel limit.
	MaxBytesPerSecond int64 `json:"max_bytes_per_second,omitempty"`
	// MaxChannelsPerClient is sets maximum number of channels per client rate limit.
	MaxChannelsPerClient int64 `json:"max_channels_per_client,omitempty"`
	// MaxConcurrentUsers is sets maximum number of concurrent users rate limit.
	MaxConcurrentUsers int64 `json:"max_concurrent_users,omitempty"`
	// MaxEventsPerSecond is sets maximum number of events per second rate per channel limit.
	MaxEventsPerSecond int64 `json:"max_events_per_second,omitempty"`
	// MaxJoinsPerSecond is sets maximum number of joins per second rate limit.
	MaxJoinsPerSecond int64 `json:"max_joins_per_second,omitempty"`
	// MaxPayloadSizeInKB is sets maximum number of payload size in KB rate limit.
	MaxPayloadSizeInKB int64 `json:"max_payload_size_in_kb,omitempty"`
	// MaxPresenceEventsPerSecond is sets maximum number of presence events per second rate limit.
	MaxPresenceEventsPerSecond int64 `json:"max_presence_events_per_second,omitempty"`
	// PostgresChangesPool is sets connection pool size used to create Postgres Changes subscriptions.
	PostgresChangesPool int64 `json:"postgres_changes_pool,omitempty"`
	// PresenceEnabled is whether to enable presence.
	PresenceEnabled bool `json:"presence_enabled"`
	// PrivateOnly is whether to only allow private channels.
	PrivateOnly bool `json:"private_only,omitempty"`
	// Suspend is disables the Realtime service for this project when true. Set to false to re-enable it.
	Suspend bool `json:"suspend,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RealtimeConfigResponse represents the RealtimeConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `AdminSuspendedAt` (`string`) — tag ``json:"admin_suspended_at,omitempty"``: AdminSuspendedAt is if set, the Realtime service has been suspended by an admin.
- `ConnectionPool` (`int64`) — tag ``json:"connection_pool,omitempty"``: ConnectionPool is sets connection pool size for Realtime Authorization.
- `MaxBytesPerSecond` (`int64`) — tag ``json:"max_bytes_per_second,omitempty"``: MaxBytesPerSecond is sets maximum number of bytes per second rate per channel limit.
- `MaxChannelsPerClient` (`int64`) — tag ``json:"max_channels_per_client,omitempty"``: MaxChannelsPerClient is sets maximum number of channels per client rate limit.
- `MaxConcurrentUsers` (`int64`) — tag ``json:"max_concurrent_users,omitempty"``: MaxConcurrentUsers is sets maximum number of concurrent users rate limit.
- `MaxEventsPerSecond` (`int64`) — tag ``json:"max_events_per_second,omitempty"``: MaxEventsPerSecond is sets maximum number of events per second rate per channel limit.
- `MaxJoinsPerSecond` (`int64`) — tag ``json:"max_joins_per_second,omitempty"``: MaxJoinsPerSecond is sets maximum number of joins per second rate limit.
- `MaxPayloadSizeInKB` (`int64`) — tag ``json:"max_payload_size_in_kb,omitempty"``: MaxPayloadSizeInKB is sets maximum number of payload size in KB rate limit.
- `MaxPresenceEventsPerSecond` (`int64`) — tag ``json:"max_presence_events_per_second,omitempty"``: MaxPresenceEventsPerSecond is sets maximum number of presence events per second rate limit.
- `PostgresChangesPool` (`int64`) — tag ``json:"postgres_changes_pool,omitempty"``: PostgresChangesPool is sets connection pool size used to create Postgres Changes subscriptions.
- `PresenceEnabled` (`bool`) — tag ``json:"presence_enabled"``: PresenceEnabled is whether to enable presence.
- `PrivateOnly` (`bool`) — tag ``json:"private_only,omitempty"``: PrivateOnly is whether to only allow private channels.
- `Suspend` (`bool`) — tag ``json:"suspend,omitempty"``: Suspend is disables the Realtime service for this project when true. Set to false to re-enable it.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x RealtimeConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RealtimeConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *RealtimeConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RealtimeConfigResponse while preserving unknown fields in Extra.

#### `type RealtimeConfigService` (struct)

```go
type RealtimeConfigService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

RealtimeConfigService provides Realtime operations on the Supabase Management API.

**Métodos:**

```go
func (s *RealtimeConfigService) GetRealtimeConfig(ctx context.Context, ref string) (*RealtimeConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*RealtimeConfigResponse`, `*Response`, `error`

GetRealtimeConfig calls GET /v1/projects/{ref}/config/realtime: Gets realtime configuration.

```go
func (s *RealtimeConfigService) ShutdownRealtime(ctx context.Context, ref string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*Response`, `error`

ShutdownRealtime calls POST /v1/projects/{ref}/config/realtime/shutdown: Shutdowns realtime connections for a project.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *RealtimeConfigService) UpdateRealtimeConfig(ctx context.Context, ref string, body UpdateRealtimeConfigBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdateRealtimeConfigBody`
- **Retornos:** `*Response`, `error`

UpdateRealtimeConfig calls PATCH /v1/projects/{ref}/config/realtime: Updates realtime configuration.

#### `type RegionsInfoV1` (struct)

```go
type RegionsInfoV1 struct {
	// All corresponds to the "all" API field.
	All RegionsInfoV1All `json:"all"`
	// Recommendations corresponds to the "recommendations" API field.
	Recommendations RegionsInfoV1Recommendations `json:"recommendations"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RegionsInfoV1 represents the RegionsInfoV1_Output payload in the Supabase Management API.

**Campos:**

- `All` (`RegionsInfoV1All`) — tag ``json:"all"``: All corresponds to the "all" API field.
- `Recommendations` (`RegionsInfoV1Recommendations`) — tag ``json:"recommendations"``: Recommendations corresponds to the "recommendations" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x RegionsInfoV1) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RegionsInfoV1 merged with any unknown fields preserved in Extra.

```go
func (x *RegionsInfoV1) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RegionsInfoV1 while preserving unknown fields in Extra.

#### `type RegionsInfoV1All` (struct)

```go
type RegionsInfoV1All struct {
	// SmartGroup corresponds to the "smartGroup" API field.
	SmartGroup []RegionsInfoV1AllSmartGroupItem `json:"smartGroup"`
	// Specific corresponds to the "specific" API field.
	Specific []RegionsInfoV1AllSpecificItem `json:"specific"`
}
```

RegionsInfoV1All represents the RegionsInfoV1.all payload in the Supabase Management API.

**Campos:**

- `SmartGroup` (`[]RegionsInfoV1AllSmartGroupItem`) — tag ``json:"smartGroup"``: SmartGroup corresponds to the "smartGroup" API field.
- `Specific` (`[]RegionsInfoV1AllSpecificItem`) — tag ``json:"specific"``: Specific corresponds to the "specific" API field.

#### `type RegionsInfoV1AllSmartGroupItem` (struct)

```go
type RegionsInfoV1AllSmartGroupItem struct {
	// Code corresponds to the "code" API field.
	Code string `json:"code"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

RegionsInfoV1AllSmartGroupItem represents the RegionsInfoV1All.smartGroupItem payload in the Supabase Management API.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code corresponds to the "code" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type RegionsInfoV1AllSpecificItem` (struct)

```go
type RegionsInfoV1AllSpecificItem struct {
	// Code corresponds to the "code" API field.
	Code string `json:"code"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Provider corresponds to the "provider" API field.
	Provider string `json:"provider"`
	// Status corresponds to the "status" API field.
	Status string `json:"status,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

RegionsInfoV1AllSpecificItem represents the RegionsInfoV1All.specificItem payload in the Supabase Management API.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code corresponds to the "code" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Provider` (`string`) — tag ``json:"provider"``: Provider corresponds to the "provider" API field.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status corresponds to the "status" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type RegionsInfoV1Recommendations` (struct)

```go
type RegionsInfoV1Recommendations struct {
	// SmartGroup corresponds to the "smartGroup" API field.
	SmartGroup RegionsInfoV1RecommendationsSmartGroup `json:"smartGroup"`
	// Specific corresponds to the "specific" API field.
	Specific []RegionsInfoV1RecommendationsSpecificItem `json:"specific"`
}
```

RegionsInfoV1Recommendations represents the RegionsInfoV1.recommendations payload in the Supabase Management API.

**Campos:**

- `SmartGroup` (`RegionsInfoV1RecommendationsSmartGroup`) — tag ``json:"smartGroup"``: SmartGroup corresponds to the "smartGroup" API field.
- `Specific` (`[]RegionsInfoV1RecommendationsSpecificItem`) — tag ``json:"specific"``: Specific corresponds to the "specific" API field.

#### `type RegionsInfoV1RecommendationsSmartGroup` (struct)

```go
type RegionsInfoV1RecommendationsSmartGroup struct {
	// Code corresponds to the "code" API field.
	Code string `json:"code"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

RegionsInfoV1RecommendationsSmartGroup represents the RegionsInfoV1Recommendations.smartGroup payload in the Supabase Management API.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code corresponds to the "code" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type RegionsInfoV1RecommendationsSpecificItem` (struct)

```go
type RegionsInfoV1RecommendationsSpecificItem struct {
	// Code corresponds to the "code" API field.
	Code string `json:"code"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Provider corresponds to the "provider" API field.
	Provider string `json:"provider"`
	// Status corresponds to the "status" API field.
	Status string `json:"status,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}
```

RegionsInfoV1RecommendationsSpecificItem represents the RegionsInfoV1Recommendations.specificItem payload in the Supabase Management API.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``: Code corresponds to the "code" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Provider` (`string`) — tag ``json:"provider"``: Provider corresponds to the "provider" API field.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status corresponds to the "status" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.

#### `type RemoveNetworkBanRequest` (struct)

```go
type RemoveNetworkBanRequest struct {
	// Identifier corresponds to the "identifier" API field.
	Identifier *string `json:"identifier,omitempty"`
	// Ipv4Addresses is list of IP addresses to unban.
	Ipv4Addresses []string `json:"ipv4_addresses"`
	// RequesterIP is include requester's public IP in the list of addresses to unban.
	RequesterIP *bool `json:"requester_ip,omitempty"`
}
```

RemoveNetworkBanRequest represents the RemoveNetworkBanRequest payload in the Supabase Management API.

**Campos:**

- `Identifier` (`*string`) — tag ``json:"identifier,omitempty"``: Identifier corresponds to the "identifier" API field.
- `Ipv4Addresses` (`[]string`) — tag ``json:"ipv4_addresses"``: Ipv4Addresses is list of IP addresses to unban.
- `RequesterIP` (`*bool`) — tag ``json:"requester_ip,omitempty"``: RequesterIP is include requester's public IP in the list of addresses to unban.

**Métodos:**

```go
func (x RemoveNetworkBanRequest) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RemoveNetworkBanRequest ensuring required Ipv4Addresses
never serializes as JSON null without mutating the caller's value.

#### `type RemoveReadReplicaBody` (struct)

```go
type RemoveReadReplicaBody struct {
	// DatabaseIdentifier corresponds to the "database_identifier" API field.
	DatabaseIdentifier string `json:"database_identifier"`
}
```

RemoveReadReplicaBody represents the RemoveReadReplicaBody payload in the Supabase Management API.

**Campos:**

- `DatabaseIdentifier` (`string`) — tag ``json:"database_identifier"``: DatabaseIdentifier corresponds to the "database_identifier" API field.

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

Response holds metadata returned by an HTTP call to the Supabase API.

**Campos:**

- `StatusCode` (`int`): StatusCode is the HTTP status code returned by the server.
- `Header` (`http.Header`): Header is a copy of the HTTP response headers.
- `RequestID` (`string`): RequestID is the request identifier returned by the server, if present.
- `RateLimit` (`RateLimit`): RateLimit holds quota metadata parsed from RateLimit-* response headers.

#### `type RestoreBackupBody` (struct)

```go
type RestoreBackupBody struct {
	// ID corresponds to the "id" API field.
	ID int64 `json:"id"`
}
```

RestoreBackupBody represents the V1RestoreBackupBody payload in the Supabase Management API.

**Campos:**

- `ID` (`int64`) — tag ``json:"id"``: ID corresponds to the "id" API field.

#### `type RestorePITRBody` (struct)

```go
type RestorePITRBody struct {
	// RecoveryTimeTargetUnix corresponds to the "recovery_time_target_unix" API field.
	RecoveryTimeTargetUnix int64 `json:"recovery_time_target_unix"`
}
```

RestorePITRBody represents the V1RestorePitrBody payload in the Supabase Management API.

**Campos:**

- `RecoveryTimeTargetUnix` (`int64`) — tag ``json:"recovery_time_target_unix"``: RecoveryTimeTargetUnix corresponds to the "recovery_time_target_unix" API field.

#### `type RestorePointPostBody` (struct)

```go
type RestorePointPostBody struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}
```

RestorePointPostBody represents the V1RestorePointPostBody payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.

#### `type RestorePointResponse` (struct)

```go
type RestorePointResponse struct {
	// CompletedOn corresponds to the "completed_on" API field.
	CompletedOn string `json:"completed_on,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

RestorePointResponse represents the V1RestorePointResponse payload in the Supabase Management API.

**Campos:**

- `CompletedOn` (`string`) — tag ``json:"completed_on,omitempty"``: CompletedOn corresponds to the "completed_on" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x RestorePointResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes RestorePointResponse merged with any unknown fields preserved in Extra.

```go
func (x *RestorePointResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes RestorePointResponse while preserving unknown fields in Extra.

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

#### `type RunQueryBody` (struct)

```go
type RunQueryBody struct {
	// DisableStatementTimeout is disable statement timeout for the query. Role-based or global timeout still apply https://supabase.com/docs/guides/database/postgres/timeouts.
	DisableStatementTimeout *bool `json:"disable_statement_timeout,omitempty"`
	// Parameters corresponds to the "parameters" API field.
	Parameters []json.RawMessage `json:"parameters,omitempty"`
	// Query corresponds to the "query" API field.
	Query string `json:"query"`
	// ReadOnly corresponds to the "read_only" API field.
	ReadOnly *bool `json:"read_only,omitempty"`
}
```

RunQueryBody represents the V1RunQueryBody payload in the Supabase Management API.

**Campos:**

- `DisableStatementTimeout` (`*bool`) — tag ``json:"disable_statement_timeout,omitempty"``: DisableStatementTimeout is disable statement timeout for the query. Role-based or global timeout still apply https://supabase.com/docs/guides/database/postgres/timeouts.
- `Parameters` (`[]json.RawMessage`) — tag ``json:"parameters,omitempty"``: Parameters corresponds to the "parameters" API field.
- `Query` (`string`) — tag ``json:"query"``: Query corresponds to the "query" API field.
- `ReadOnly` (`*bool`) — tag ``json:"read_only,omitempty"``: ReadOnly corresponds to the "read_only" API field.

#### `type SSLEnforcementRequest` (struct)

```go
type SSLEnforcementRequest struct {
	// RequestedConfig corresponds to the "requestedConfig" API field.
	RequestedConfig SSLEnforcementRequestRequestedConfig `json:"requestedConfig"`
}
```

SSLEnforcementRequest represents the SslEnforcementRequest payload in the Supabase Management API.

**Campos:**

- `RequestedConfig` (`SSLEnforcementRequestRequestedConfig`) — tag ``json:"requestedConfig"``: RequestedConfig corresponds to the "requestedConfig" API field.

#### `type SSLEnforcementRequestRequestedConfig` (struct)

```go
type SSLEnforcementRequestRequestedConfig struct {
	// Database corresponds to the "database" API field.
	Database bool `json:"database"`
}
```

SSLEnforcementRequestRequestedConfig represents the SSLEnforcementRequest.requestedConfig payload in the Supabase Management API.

**Campos:**

- `Database` (`bool`) — tag ``json:"database"``: Database corresponds to the "database" API field.

#### `type SSLEnforcementResponse` (struct)

```go
type SSLEnforcementResponse struct {
	// AppliedSuccessfully corresponds to the "appliedSuccessfully" API field.
	AppliedSuccessfully bool `json:"appliedSuccessfully"`
	// CurrentConfig corresponds to the "currentConfig" API field.
	CurrentConfig SSLEnforcementResponseCurrentConfig `json:"currentConfig"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SSLEnforcementResponse represents the SslEnforcementResponse_Output payload in the Supabase Management API.

**Campos:**

- `AppliedSuccessfully` (`bool`) — tag ``json:"appliedSuccessfully"``: AppliedSuccessfully corresponds to the "appliedSuccessfully" API field.
- `CurrentConfig` (`SSLEnforcementResponseCurrentConfig`) — tag ``json:"currentConfig"``: CurrentConfig corresponds to the "currentConfig" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x SSLEnforcementResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SSLEnforcementResponse merged with any unknown fields preserved in Extra.

```go
func (x *SSLEnforcementResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SSLEnforcementResponse while preserving unknown fields in Extra.

#### `type SSLEnforcementResponseCurrentConfig` (struct)

```go
type SSLEnforcementResponseCurrentConfig struct {
	// Database corresponds to the "database" API field.
	Database bool `json:"database"`
}
```

SSLEnforcementResponseCurrentConfig represents the SSLEnforcementResponse.currentConfig payload in the Supabase Management API.

**Campos:**

- `Database` (`bool`) — tag ``json:"database"``: Database corresponds to the "database" API field.

#### `type Secret` (struct)

```go
type Secret struct {
	// value points to the raw credential. fmt cannot call methods on values held
	// in unexported fields, so it prints them by reflection; behind a pointer it
	// prints an address instead of the credential.
	value *string
	// wire enables MarshalJSON and MarshalText to emit the raw credential on
	// internal wire copies created by marshalWireJSON. String, GoString,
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

#### `type SecretInput` (struct)

```go
type SecretInput struct {
	// Name is secret name must not start with the SUPABASE_ prefix.
	Name string `json:"name"`
	// Value corresponds to the "value" API field.
	Value Secret `json:"value"`
}
```

SecretInput represents the CreateSecretBody payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is secret name must not start with the SUPABASE_ prefix.
- `Value` (`Secret`) — tag ``json:"value"``: Value corresponds to the "value" API field.

#### `type SecretResponse` (struct)

```go
type SecretResponse struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Value corresponds to the "value" API field.
	Value Secret `json:"value"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SecretResponse represents the SecretResponse_Output payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.
- `Value` (`Secret`) — tag ``json:"value"``: Value corresponds to the "value" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x SecretResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SecretResponse merged with any unknown fields preserved in Extra.

```go
func (x *SecretResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SecretResponse while preserving unknown fields in Extra.

#### `type SecretsCreateProjectAPIKeyParams` (struct)

```go
type SecretsCreateProjectAPIKeyParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Reveal string
}
```

SecretsCreateProjectAPIKeyParams holds query parameters for [SecretsService.CreateProjectAPIKey].

**Campos:**

- `Reveal` (`string`): Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.

#### `type SecretsDeleteProjectAPIKeyParams` (struct)

```go
type SecretsDeleteProjectAPIKeyParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string, true or false.
	Reveal string
	// WasCompromised sets the "was_compromised" query parameter: Boolean string, true or false.
	WasCompromised string
	// Reason sets the "reason" query parameter.
	Reason string
}
```

SecretsDeleteProjectAPIKeyParams holds query parameters for [SecretsService.DeleteProjectAPIKey].

**Campos:**

- `Reveal` (`string`): Reveal sets the "reveal" query parameter: Boolean string, true or false.
- `WasCompromised` (`string`): WasCompromised sets the "was_compromised" query parameter: Boolean string, true or false.
- `Reason` (`string`): Reason sets the "reason" query parameter.

#### `type SecretsGetProjectAPIKeyParams` (struct)

```go
type SecretsGetProjectAPIKeyParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Reveal string
}
```

SecretsGetProjectAPIKeyParams holds query parameters for [SecretsService.GetProjectAPIKey].

**Campos:**

- `Reveal` (`string`): Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.

#### `type SecretsGetProjectAPIKeysParams` (struct)

```go
type SecretsGetProjectAPIKeysParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Reveal string
}
```

SecretsGetProjectAPIKeysParams holds query parameters for [SecretsService.GetProjectAPIKeys].

**Campos:**

- `Reveal` (`string`): Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.

#### `type SecretsService` (struct)

```go
type SecretsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

SecretsService provides Secrets operations on the Supabase Management API.

**Métodos:**

```go
func (s *SecretsService) BulkCreateSecrets(ctx context.Context, ref string, body []SecretInput) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body []SecretInput`
- **Retornos:** `*Response`, `error`

BulkCreateSecrets calls POST /v1/projects/{ref}/secrets: Bulk create secrets.

```go
func (s *SecretsService) BulkDeleteSecrets(ctx context.Context, ref string, body []string) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body []string`
- **Retornos:** `*Response`, `error`

BulkDeleteSecrets calls DELETE /v1/projects/{ref}/secrets: Bulk delete secrets.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *SecretsService) CreateProjectAPIKey(ctx context.Context, ref string, body CreateAPIKeyBody, params *SecretsCreateProjectAPIKeyParams) (*APIKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body CreateAPIKeyBody`, `params *SecretsCreateProjectAPIKeyParams`
- **Retornos:** `*APIKeyResponse`, `*Response`, `error`

CreateProjectAPIKey calls POST /v1/projects/{ref}/api-keys: Creates a new API key for the project.

```go
func (s *SecretsService) DeleteProjectAPIKey(ctx context.Context, ref string, iD string, params *SecretsDeleteProjectAPIKeyParams) (*APIKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `iD string`, `params *SecretsDeleteProjectAPIKeyParams`
- **Retornos:** `*APIKeyResponse`, `*Response`, `error`

DeleteProjectAPIKey calls DELETE /v1/projects/{ref}/api-keys/{id}: Deletes an API key for the project.

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *SecretsService) GetPgsodiumConfig(ctx context.Context, ref string) (*PgsodiumConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*PgsodiumConfigResponse`, `*Response`, `error`

GetPgsodiumConfig calls GET /v1/projects/{ref}/pgsodium: Gets project's pgsodium config.

```go
func (s *SecretsService) GetProjectAPIKey(ctx context.Context, ref string, iD string, params *SecretsGetProjectAPIKeyParams) (*APIKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `iD string`, `params *SecretsGetProjectAPIKeyParams`
- **Retornos:** `*APIKeyResponse`, `*Response`, `error`

GetProjectAPIKey calls GET /v1/projects/{ref}/api-keys/{id}: Get API key.

```go
func (s *SecretsService) GetProjectAPIKeys(ctx context.Context, ref string, params *SecretsGetProjectAPIKeysParams) ([]APIKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *SecretsGetProjectAPIKeysParams`
- **Retornos:** `[]APIKeyResponse`, `*Response`, `error`

GetProjectAPIKeys calls GET /v1/projects/{ref}/api-keys: Get project api keys.

```go
func (s *SecretsService) GetProjectLegacyAPIKeys(ctx context.Context, ref string) (*LegacyAPIKeysResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*LegacyAPIKeysResponse`, `*Response`, `error`

GetProjectLegacyAPIKeys calls GET /v1/projects/{ref}/api-keys/legacy: Check whether JWT based legacy (anon, service_role) API keys are enabled. This API endpoint will be removed in the future, check for HTTP 404 Not Found..

```go
func (s *SecretsService) ListSecrets(ctx context.Context, ref string) ([]SecretResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `[]SecretResponse`, `*Response`, `error`

ListSecrets calls GET /v1/projects/{ref}/secrets: List all secrets.

```go
func (s *SecretsService) UpdatePgsodiumRootKey(ctx context.Context, ref string, body UpdatePgsodiumConfigBody) (*PgsodiumConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdatePgsodiumConfigBody`
- **Retornos:** `*PgsodiumConfigResponse`, `*Response`, `error`

UpdatePgsodiumRootKey calls PUT /v1/projects/{ref}/pgsodium: Updates project's pgsodium config. Updating the root_key can cause all data encrypted with the older key to become inaccessible..

Warning: this is a destructive or state-mutating operation and is never
retried automatically after failure.

```go
func (s *SecretsService) UpdateProjectAPIKey(ctx context.Context, ref string, iD string, body UpdateAPIKeyBody, params *SecretsUpdateProjectAPIKeyParams) (*APIKeyResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `iD string`, `body UpdateAPIKeyBody`, `params *SecretsUpdateProjectAPIKeyParams`
- **Retornos:** `*APIKeyResponse`, `*Response`, `error`

UpdateProjectAPIKey calls PATCH /v1/projects/{ref}/api-keys/{id}: Updates an API key for the project.

```go
func (s *SecretsService) UpdateProjectLegacyAPIKeys(ctx context.Context, ref string, params *SecretsUpdateProjectLegacyAPIKeysParams) (*LegacyAPIKeysResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `params *SecretsUpdateProjectLegacyAPIKeysParams`
- **Retornos:** `*LegacyAPIKeysResponse`, `*Response`, `error`

UpdateProjectLegacyAPIKeys calls PUT /v1/projects/{ref}/api-keys/legacy: Disable or re-enable JWT based legacy (anon, service_role) API keys. This API endpoint will be removed in the future, check for HTTP 404 Not Found..

#### `type SecretsUpdateProjectAPIKeyParams` (struct)

```go
type SecretsUpdateProjectAPIKeyParams struct {
	// Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Reveal string
}
```

SecretsUpdateProjectAPIKeyParams holds query parameters for [SecretsService.UpdateProjectAPIKey].

**Campos:**

- `Reveal` (`string`): Reveal sets the "reveal" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.

#### `type SecretsUpdateProjectLegacyAPIKeysParams` (struct)

```go
type SecretsUpdateProjectLegacyAPIKeysParams struct {
	// Enabled sets the "enabled" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.
	Enabled string
}
```

SecretsUpdateProjectLegacyAPIKeysParams holds query parameters for [SecretsService.UpdateProjectLegacyAPIKeys].

**Campos:**

- `Enabled` (`string`): Enabled sets the "enabled" query parameter: Boolean string. Truthy values: `true`, `1`, `yes`, `on`, `y`, `enabled` Falsy values: `false`, `0`, `no`, `off`, `n`, `disabled`.

#### `type ServiceHealthResponse` (struct)

```go
type ServiceHealthResponse struct {
	// Error corresponds to the "error" API field.
	Error string `json:"error,omitempty"`
	// Healthy is deprecated. Use `status` instead.
	Healthy bool `json:"healthy"`
	// Info corresponds to the "info" API field.
	Info *ServiceHealthResponseInfo `json:"info,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ServiceHealthResponse represents the V1ServiceHealthResponse_Output payload in the Supabase Management API.

**Campos:**

- `Error` (`string`) — tag ``json:"error,omitempty"``: Error corresponds to the "error" API field.
- `Healthy` (`bool`) — tag ``json:"healthy"``: Healthy is deprecated. Use `status` instead.
- `Info` (`*ServiceHealthResponseInfo`) — tag ``json:"info,omitempty"``: Info corresponds to the "info" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ServiceHealthResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ServiceHealthResponse merged with any unknown fields preserved in Extra.

```go
func (x *ServiceHealthResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ServiceHealthResponse while preserving unknown fields in Extra.

#### `type ServiceHealthResponseInfo` (struct)

```go
type ServiceHealthResponseInfo struct {
	// Description corresponds to the "description" API field.
	Description string `json:"description,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Version corresponds to the "version" API field.
	Version string `json:"version,omitempty"`
	// ConnectedCluster corresponds to the "connected_cluster" API field.
	ConnectedCluster int64 `json:"connected_cluster,omitempty"`
	// DBConnected corresponds to the "db_connected" API field.
	DBConnected bool `json:"db_connected,omitempty"`
	// Healthy is deprecated. Use `status` instead.
	Healthy bool `json:"healthy,omitempty"`
	// ReplicationConnected corresponds to the "replication_connected" API field.
	ReplicationConnected bool `json:"replication_connected,omitempty"`
	// DBSchema corresponds to the "db_schema" API field.
	DBSchema string `json:"db_schema,omitempty"`
}
```

ServiceHealthResponseInfo represents the ServiceHealthResponse.info payload in the Supabase Management API.

**Campos:**

- `Description` (`string`) — tag ``json:"description,omitempty"``: Description corresponds to the "description" API field.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Version` (`string`) — tag ``json:"version,omitempty"``: Version corresponds to the "version" API field.
- `ConnectedCluster` (`int64`) — tag ``json:"connected_cluster,omitempty"``: ConnectedCluster corresponds to the "connected_cluster" API field.
- `DBConnected` (`bool`) — tag ``json:"db_connected,omitempty"``: DBConnected corresponds to the "db_connected" API field.
- `Healthy` (`bool`) — tag ``json:"healthy,omitempty"``: Healthy is deprecated. Use `status` instead.
- `ReplicationConnected` (`bool`) — tag ``json:"replication_connected,omitempty"``: ReplicationConnected corresponds to the "replication_connected" API field.
- `DBSchema` (`string`) — tag ``json:"db_schema,omitempty"``: DBSchema corresponds to the "db_schema" API field.

#### `type SetUpReadReplicaBody` (struct)

```go
type SetUpReadReplicaBody struct {
	// ReadReplicaRegion is region you want your read replica to reside in.
	ReadReplicaRegion string `json:"read_replica_region"`
}
```

SetUpReadReplicaBody represents the SetUpReadReplicaBody payload in the Supabase Management API.

**Campos:**

- `ReadReplicaRegion` (`string`) — tag ``json:"read_replica_region"``: ReadReplicaRegion is region you want your read replica to reside in.

#### `type SigningKeyResponse` (struct)

```go
type SigningKeyResponse struct {
	// Algorithm corresponds to the "algorithm" API field.
	Algorithm string `json:"algorithm"`
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// PublicJWK corresponds to the "public_jwk" API field.
	PublicJWK json.RawMessage `json:"public_jwk,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SigningKeyResponse represents the SigningKeyResponse_Output payload in the Supabase Management API.

**Campos:**

- `Algorithm` (`string`) — tag ``json:"algorithm"``: Algorithm corresponds to the "algorithm" API field.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `PublicJWK` (`json.RawMessage`) — tag ``json:"public_jwk,omitempty"``: PublicJWK corresponds to the "public_jwk" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x SigningKeyResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SigningKeyResponse merged with any unknown fields preserved in Extra.

```go
func (x *SigningKeyResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SigningKeyResponse while preserving unknown fields in Extra.

#### `type SigningKeysResponse` (struct)

```go
type SigningKeysResponse struct {
	// Keys corresponds to the "keys" API field.
	Keys []SigningKeysResponseKeysItem `json:"keys"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SigningKeysResponse represents the SigningKeysResponse_Output payload in the Supabase Management API.

**Campos:**

- `Keys` (`[]SigningKeysResponseKeysItem`) — tag ``json:"keys"``: Keys corresponds to the "keys" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x SigningKeysResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SigningKeysResponse merged with any unknown fields preserved in Extra.

```go
func (x *SigningKeysResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SigningKeysResponse while preserving unknown fields in Extra.

#### `type SigningKeysResponseKeysItem` (struct)

```go
type SigningKeysResponseKeysItem struct {
	// Algorithm corresponds to the "algorithm" API field.
	Algorithm string `json:"algorithm"`
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// PublicJWK corresponds to the "public_jwk" API field.
	PublicJWK json.RawMessage `json:"public_jwk,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
}
```

SigningKeysResponseKeysItem represents the SigningKeysResponse.keysItem payload in the Supabase Management API.

**Campos:**

- `Algorithm` (`string`) — tag ``json:"algorithm"``: Algorithm corresponds to the "algorithm" API field.
- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `PublicJWK` (`json.RawMessage`) — tag ``json:"public_jwk,omitempty"``: PublicJWK corresponds to the "public_jwk" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.

#### `type SnippetList` (struct)

```go
type SnippetList struct {
	// Cursor corresponds to the "cursor" API field.
	Cursor string `json:"cursor,omitempty"`
	// Data corresponds to the "data" API field.
	Data []SnippetListDataItem `json:"data"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SnippetList represents the SnippetList_Output payload in the Supabase Management API.

**Campos:**

- `Cursor` (`string`) — tag ``json:"cursor,omitempty"``: Cursor corresponds to the "cursor" API field.
- `Data` (`[]SnippetListDataItem`) — tag ``json:"data"``: Data corresponds to the "data" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x SnippetList) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SnippetList merged with any unknown fields preserved in Extra.

```go
func (x *SnippetList) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SnippetList while preserving unknown fields in Extra.

#### `type SnippetListDataItem` (struct)

```go
type SnippetListDataItem struct {
	// Description corresponds to the "description" API field.
	Description string `json:"description,omitempty"`
	// Favorite corresponds to the "favorite" API field.
	Favorite bool `json:"favorite"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Owner corresponds to the "owner" API field.
	Owner SnippetListDataItemOwner `json:"owner"`
	// Project corresponds to the "project" API field.
	Project SnippetListDataItemProject `json:"project"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// UpdatedBy corresponds to the "updated_by" API field.
	UpdatedBy SnippetListDataItemUpdatedBy `json:"updated_by"`
	// Visibility corresponds to the "visibility" API field.
	Visibility string `json:"visibility"`
}
```

SnippetListDataItem represents the SnippetList.dataItem payload in the Supabase Management API.

**Campos:**

- `Description` (`string`) — tag ``json:"description,omitempty"``: Description corresponds to the "description" API field.
- `Favorite` (`bool`) — tag ``json:"favorite"``: Favorite corresponds to the "favorite" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `InsertedAt` (`string`) — tag ``json:"inserted_at"``: InsertedAt corresponds to the "inserted_at" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Owner` (`SnippetListDataItemOwner`) — tag ``json:"owner"``: Owner corresponds to the "owner" API field.
- `Project` (`SnippetListDataItemProject`) — tag ``json:"project"``: Project corresponds to the "project" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `UpdatedBy` (`SnippetListDataItemUpdatedBy`) — tag ``json:"updated_by"``: UpdatedBy corresponds to the "updated_by" API field.
- `Visibility` (`string`) — tag ``json:"visibility"``: Visibility corresponds to the "visibility" API field.

#### `type SnippetListDataItemOwner` (struct)

```go
type SnippetListDataItemOwner struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
}
```

SnippetListDataItemOwner represents the SnippetListDataItem.owner payload in the Supabase Management API.

**Campos:**

- `ID` (`float64`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Username` (`string`) — tag ``json:"username"``: Username corresponds to the "username" API field.

#### `type SnippetListDataItemProject` (struct)

```go
type SnippetListDataItemProject struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}
```

SnippetListDataItemProject represents the SnippetListDataItem.project payload in the Supabase Management API.

**Campos:**

- `ID` (`float64`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.

#### `type SnippetListDataItemUpdatedBy` (struct)

```go
type SnippetListDataItemUpdatedBy struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
}
```

SnippetListDataItemUpdatedBy represents the SnippetListDataItem.updated_by payload in the Supabase Management API.

**Campos:**

- `ID` (`float64`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Username` (`string`) — tag ``json:"username"``: Username corresponds to the "username" API field.

#### `type SnippetResponse` (struct)

```go
type SnippetResponse struct {
	// Content corresponds to the "content" API field.
	Content SnippetResponseContent `json:"content"`
	// Description corresponds to the "description" API field.
	Description string `json:"description,omitempty"`
	// Favorite corresponds to the "favorite" API field.
	Favorite bool `json:"favorite"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Owner corresponds to the "owner" API field.
	Owner SnippetResponseOwner `json:"owner"`
	// Project corresponds to the "project" API field.
	Project SnippetResponseProject `json:"project"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// UpdatedBy corresponds to the "updated_by" API field.
	UpdatedBy SnippetResponseUpdatedBy `json:"updated_by"`
	// Visibility corresponds to the "visibility" API field.
	Visibility string `json:"visibility"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SnippetResponse represents the SnippetResponse_Output payload in the Supabase Management API.

**Campos:**

- `Content` (`SnippetResponseContent`) — tag ``json:"content"``: Content corresponds to the "content" API field.
- `Description` (`string`) — tag ``json:"description,omitempty"``: Description corresponds to the "description" API field.
- `Favorite` (`bool`) — tag ``json:"favorite"``: Favorite corresponds to the "favorite" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `InsertedAt` (`string`) — tag ``json:"inserted_at"``: InsertedAt corresponds to the "inserted_at" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Owner` (`SnippetResponseOwner`) — tag ``json:"owner"``: Owner corresponds to the "owner" API field.
- `Project` (`SnippetResponseProject`) — tag ``json:"project"``: Project corresponds to the "project" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `UpdatedBy` (`SnippetResponseUpdatedBy`) — tag ``json:"updated_by"``: UpdatedBy corresponds to the "updated_by" API field.
- `Visibility` (`string`) — tag ``json:"visibility"``: Visibility corresponds to the "visibility" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x SnippetResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SnippetResponse merged with any unknown fields preserved in Extra.

```go
func (x *SnippetResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SnippetResponse while preserving unknown fields in Extra.

#### `type SnippetResponseContent` (struct)

```go
type SnippetResponseContent struct {
	// Favorite is deprecated: Rely on root-level favorite property instead.
	Favorite bool `json:"favorite,omitempty"`
	// SchemaVersion corresponds to the "schema_version" API field.
	SchemaVersion string `json:"schema_version,omitempty"`
	// SQL corresponds to the "sql" API field.
	SQL string `json:"sql"`
}
```

SnippetResponseContent represents the SnippetResponse.content payload in the Supabase Management API.

**Campos:**

- `Favorite` (`bool`) — tag ``json:"favorite,omitempty"``: Favorite is deprecated: Rely on root-level favorite property instead.
- `SchemaVersion` (`string`) — tag ``json:"schema_version,omitempty"``: SchemaVersion corresponds to the "schema_version" API field.
- `SQL` (`string`) — tag ``json:"sql"``: SQL corresponds to the "sql" API field.

#### `type SnippetResponseOwner` (struct)

```go
type SnippetResponseOwner struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
}
```

SnippetResponseOwner represents the SnippetResponse.owner payload in the Supabase Management API.

**Campos:**

- `ID` (`float64`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Username` (`string`) — tag ``json:"username"``: Username corresponds to the "username" API field.

#### `type SnippetResponseProject` (struct)

```go
type SnippetResponseProject struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}
```

SnippetResponseProject represents the SnippetResponse.project payload in the Supabase Management API.

**Campos:**

- `ID` (`float64`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.

#### `type SnippetResponseUpdatedBy` (struct)

```go
type SnippetResponseUpdatedBy struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
}
```

SnippetResponseUpdatedBy represents the SnippetResponse.updated_by payload in the Supabase Management API.

**Campos:**

- `ID` (`float64`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Username` (`string`) — tag ``json:"username"``: Username corresponds to the "username" API field.

#### `type StorageBucketResponse` (struct)

```go
type StorageBucketResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Owner corresponds to the "owner" API field.
	Owner string `json:"owner"`
	// Public corresponds to the "public" API field.
	Public bool `json:"public"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

StorageBucketResponse represents the V1StorageBucketResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at"``: CreatedAt corresponds to the "created_at" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.
- `Owner` (`string`) — tag ``json:"owner"``: Owner corresponds to the "owner" API field.
- `Public` (`bool`) — tag ``json:"public"``: Public corresponds to the "public" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x StorageBucketResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes StorageBucketResponse merged with any unknown fields preserved in Extra.

```go
func (x *StorageBucketResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes StorageBucketResponse while preserving unknown fields in Extra.

#### `type StorageConfigResponse` (struct)

```go
type StorageConfigResponse struct {
	// Capabilities corresponds to the "capabilities" API field.
	Capabilities StorageConfigResponseCapabilities `json:"capabilities"`
	// External corresponds to the "external" API field.
	External StorageConfigResponseExternal `json:"external"`
	// Features corresponds to the "features" API field.
	Features StorageConfigResponseFeatures `json:"features"`
	// FileSizeLimit corresponds to the "fileSizeLimit" API field.
	FileSizeLimit int64 `json:"fileSizeLimit"`
	// MigrationVersion corresponds to the "migrationVersion" API field.
	MigrationVersion string `json:"migrationVersion,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

StorageConfigResponse represents the StorageConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `Capabilities` (`StorageConfigResponseCapabilities`) — tag ``json:"capabilities"``: Capabilities corresponds to the "capabilities" API field.
- `External` (`StorageConfigResponseExternal`) — tag ``json:"external"``: External corresponds to the "external" API field.
- `Features` (`StorageConfigResponseFeatures`) — tag ``json:"features"``: Features corresponds to the "features" API field.
- `FileSizeLimit` (`int64`) — tag ``json:"fileSizeLimit"``: FileSizeLimit corresponds to the "fileSizeLimit" API field.
- `MigrationVersion` (`string`) — tag ``json:"migrationVersion,omitempty"``: MigrationVersion corresponds to the "migrationVersion" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x StorageConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes StorageConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *StorageConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes StorageConfigResponse while preserving unknown fields in Extra.

#### `type StorageConfigResponseCapabilities` (struct)

```go
type StorageConfigResponseCapabilities struct {
	// IcebergCatalog corresponds to the "iceberg_catalog" API field.
	IcebergCatalog bool `json:"iceberg_catalog"`
	// ListV2 corresponds to the "list_v2" API field.
	ListV2 bool `json:"list_v2"`
	// ObjectVersioning corresponds to the "object_versioning" API field.
	ObjectVersioning bool `json:"object_versioning"`
}
```

StorageConfigResponseCapabilities represents the StorageConfigResponse.capabilities payload in the Supabase Management API.

**Campos:**

- `IcebergCatalog` (`bool`) — tag ``json:"iceberg_catalog"``: IcebergCatalog corresponds to the "iceberg_catalog" API field.
- `ListV2` (`bool`) — tag ``json:"list_v2"``: ListV2 corresponds to the "list_v2" API field.
- `ObjectVersioning` (`bool`) — tag ``json:"object_versioning"``: ObjectVersioning corresponds to the "object_versioning" API field.

#### `type StorageConfigResponseExternal` (struct)

```go
type StorageConfigResponseExternal struct {
	// UpstreamTarget corresponds to the "upstreamTarget" API field.
	UpstreamTarget string `json:"upstreamTarget"`
}
```

StorageConfigResponseExternal represents the StorageConfigResponse.external payload in the Supabase Management API.

**Campos:**

- `UpstreamTarget` (`string`) — tag ``json:"upstreamTarget"``: UpstreamTarget corresponds to the "upstreamTarget" API field.

#### `type StorageConfigResponseFeatures` (struct)

```go
type StorageConfigResponseFeatures struct {
	// IcebergCatalog corresponds to the "icebergCatalog" API field.
	IcebergCatalog StorageConfigResponseFeaturesIcebergCatalog `json:"icebergCatalog"`
	// ImageTransformation corresponds to the "imageTransformation" API field.
	ImageTransformation StorageConfigResponseFeaturesImageTransformation `json:"imageTransformation"`
	// PurgeCache corresponds to the "purgeCache" API field.
	PurgeCache StorageConfigResponseFeaturesPurgeCache `json:"purgeCache"`
	// S3Protocol corresponds to the "s3Protocol" API field.
	S3Protocol StorageConfigResponseFeaturesS3Protocol `json:"s3Protocol"`
	// VectorBuckets corresponds to the "vectorBuckets" API field.
	VectorBuckets StorageConfigResponseFeaturesVectorBuckets `json:"vectorBuckets"`
}
```

StorageConfigResponseFeatures represents the StorageConfigResponse.features payload in the Supabase Management API.

**Campos:**

- `IcebergCatalog` (`StorageConfigResponseFeaturesIcebergCatalog`) — tag ``json:"icebergCatalog"``: IcebergCatalog corresponds to the "icebergCatalog" API field.
- `ImageTransformation` (`StorageConfigResponseFeaturesImageTransformation`) — tag ``json:"imageTransformation"``: ImageTransformation corresponds to the "imageTransformation" API field.
- `PurgeCache` (`StorageConfigResponseFeaturesPurgeCache`) — tag ``json:"purgeCache"``: PurgeCache corresponds to the "purgeCache" API field.
- `S3Protocol` (`StorageConfigResponseFeaturesS3Protocol`) — tag ``json:"s3Protocol"``: S3Protocol corresponds to the "s3Protocol" API field.
- `VectorBuckets` (`StorageConfigResponseFeaturesVectorBuckets`) — tag ``json:"vectorBuckets"``: VectorBuckets corresponds to the "vectorBuckets" API field.

#### `type StorageConfigResponseFeaturesIcebergCatalog` (struct)

```go
type StorageConfigResponseFeaturesIcebergCatalog struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// MaxCatalogs corresponds to the "maxCatalogs" API field.
	MaxCatalogs int64 `json:"maxCatalogs"`
	// MaxNamespaces corresponds to the "maxNamespaces" API field.
	MaxNamespaces int64 `json:"maxNamespaces"`
	// MaxTables corresponds to the "maxTables" API field.
	MaxTables int64 `json:"maxTables"`
}
```

StorageConfigResponseFeaturesIcebergCatalog represents the StorageConfigResponseFeatures.icebergCatalog payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.
- `MaxCatalogs` (`int64`) — tag ``json:"maxCatalogs"``: MaxCatalogs corresponds to the "maxCatalogs" API field.
- `MaxNamespaces` (`int64`) — tag ``json:"maxNamespaces"``: MaxNamespaces corresponds to the "maxNamespaces" API field.
- `MaxTables` (`int64`) — tag ``json:"maxTables"``: MaxTables corresponds to the "maxTables" API field.

#### `type StorageConfigResponseFeaturesImageTransformation` (struct)

```go
type StorageConfigResponseFeaturesImageTransformation struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}
```

StorageConfigResponseFeaturesImageTransformation represents the StorageConfigResponseFeatures.imageTransformation payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.

#### `type StorageConfigResponseFeaturesPurgeCache` (struct)

```go
type StorageConfigResponseFeaturesPurgeCache struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}
```

StorageConfigResponseFeaturesPurgeCache represents the StorageConfigResponseFeatures.purgeCache payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.

#### `type StorageConfigResponseFeaturesS3Protocol` (struct)

```go
type StorageConfigResponseFeaturesS3Protocol struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}
```

StorageConfigResponseFeaturesS3Protocol represents the StorageConfigResponseFeatures.s3Protocol payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.

#### `type StorageConfigResponseFeaturesVectorBuckets` (struct)

```go
type StorageConfigResponseFeaturesVectorBuckets struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// MaxBuckets corresponds to the "maxBuckets" API field.
	MaxBuckets int64 `json:"maxBuckets"`
	// MaxIndexes corresponds to the "maxIndexes" API field.
	MaxIndexes int64 `json:"maxIndexes"`
}
```

StorageConfigResponseFeaturesVectorBuckets represents the StorageConfigResponseFeatures.vectorBuckets payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.
- `MaxBuckets` (`int64`) — tag ``json:"maxBuckets"``: MaxBuckets corresponds to the "maxBuckets" API field.
- `MaxIndexes` (`int64`) — tag ``json:"maxIndexes"``: MaxIndexes corresponds to the "maxIndexes" API field.

#### `type StorageConfigService` (struct)

```go
type StorageConfigService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}
```

StorageConfigService provides Storage operations on the Supabase Management API.

**Métodos:**

```go
func (s *StorageConfigService) GetStorageConfig(ctx context.Context, ref string) (*StorageConfigResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `*StorageConfigResponse`, `*Response`, `error`

GetStorageConfig calls GET /v1/projects/{ref}/config/storage: Gets project's storage config.

```go
func (s *StorageConfigService) ListBuckets(ctx context.Context, ref string) ([]StorageBucketResponse, *Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`
- **Retornos:** `[]StorageBucketResponse`, `*Response`, `error`

ListBuckets calls GET /v1/projects/{ref}/storage/buckets: Lists all buckets.

```go
func (s *StorageConfigService) UpdateStorageConfig(ctx context.Context, ref string, body UpdateStorageConfigBody) (*Response, error)
```

- **Parâmetros:** `ctx context.Context`, `ref string`, `body UpdateStorageConfigBody`
- **Retornos:** `*Response`, `error`

UpdateStorageConfig calls PATCH /v1/projects/{ref}/config/storage: Updates project's storage config.

#### `type StreamableFile` (struct)

```go
type StreamableFile struct {
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

StreamableFile represents the StreamableFile payload in the Supabase Management API.

**Campos:**

- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x StreamableFile) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes StreamableFile merged with any unknown fields preserved in Extra.

```go
func (x *StreamableFile) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes StreamableFile while preserving unknown fields in Extra.

#### `type SubdomainAvailabilityResponse` (struct)

```go
type SubdomainAvailabilityResponse struct {
	// Available corresponds to the "available" API field.
	Available bool `json:"available"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SubdomainAvailabilityResponse represents the SubdomainAvailabilityResponse_Output payload in the Supabase Management API.

**Campos:**

- `Available` (`bool`) — tag ``json:"available"``: Available corresponds to the "available" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x SubdomainAvailabilityResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SubdomainAvailabilityResponse merged with any unknown fields preserved in Extra.

```go
func (x *SubdomainAvailabilityResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SubdomainAvailabilityResponse while preserving unknown fields in Extra.

#### `type SupavisorConfigResponse` (struct)

```go
type SupavisorConfigResponse struct {
	// ConnectionString is use connection_string instead.
	ConnectionString string `json:"connectionString"`
	// ConnectionString2 corresponds to the "connection_string" API field.
	ConnectionString2 Secret `json:"connection_string"`
	// DatabaseType corresponds to the "database_type" API field.
	DatabaseType string `json:"database_type"`
	// DBHost corresponds to the "db_host" API field.
	DBHost string `json:"db_host"`
	// DBName corresponds to the "db_name" API field.
	DBName string `json:"db_name"`
	// DBPort corresponds to the "db_port" API field.
	DBPort int64 `json:"db_port"`
	// DBUser corresponds to the "db_user" API field.
	DBUser string `json:"db_user"`
	// DefaultPoolSize corresponds to the "default_pool_size" API field.
	DefaultPoolSize int64 `json:"default_pool_size,omitempty"`
	// Identifier corresponds to the "identifier" API field.
	Identifier string `json:"identifier"`
	// IsUsingScramAuth corresponds to the "is_using_scram_auth" API field.
	IsUsingScramAuth bool `json:"is_using_scram_auth"`
	// MaxClientConn corresponds to the "max_client_conn" API field.
	MaxClientConn int64 `json:"max_client_conn,omitempty"`
	// PoolMode corresponds to the "pool_mode" API field.
	PoolMode string `json:"pool_mode"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

SupavisorConfigResponse represents the SupavisorConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `ConnectionString` (`string`) — tag ``json:"connectionString"``: ConnectionString is use connection_string instead.
- `ConnectionString2` (`Secret`) — tag ``json:"connection_string"``: ConnectionString2 corresponds to the "connection_string" API field.
- `DatabaseType` (`string`) — tag ``json:"database_type"``: DatabaseType corresponds to the "database_type" API field.
- `DBHost` (`string`) — tag ``json:"db_host"``: DBHost corresponds to the "db_host" API field.
- `DBName` (`string`) — tag ``json:"db_name"``: DBName corresponds to the "db_name" API field.
- `DBPort` (`int64`) — tag ``json:"db_port"``: DBPort corresponds to the "db_port" API field.
- `DBUser` (`string`) — tag ``json:"db_user"``: DBUser corresponds to the "db_user" API field.
- `DefaultPoolSize` (`int64`) — tag ``json:"default_pool_size,omitempty"``: DefaultPoolSize corresponds to the "default_pool_size" API field.
- `Identifier` (`string`) — tag ``json:"identifier"``: Identifier corresponds to the "identifier" API field.
- `IsUsingScramAuth` (`bool`) — tag ``json:"is_using_scram_auth"``: IsUsingScramAuth corresponds to the "is_using_scram_auth" API field.
- `MaxClientConn` (`int64`) — tag ``json:"max_client_conn,omitempty"``: MaxClientConn corresponds to the "max_client_conn" API field.
- `PoolMode` (`string`) — tag ``json:"pool_mode"``: PoolMode corresponds to the "pool_mode" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x SupavisorConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes SupavisorConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *SupavisorConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes SupavisorConfigResponse while preserving unknown fields in Extra.

#### `type ThirdPartyAuth` (struct)

```go
type ThirdPartyAuth struct {
	// CustomJWKS is deprecated: has no effect. Signing keys are only resolved from `jwks_url` or `oidc_issuer_url`.
	CustomJWKS json.RawMessage `json:"custom_jwks,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// JWKSURL corresponds to the "jwks_url" API field.
	JWKSURL string `json:"jwks_url,omitempty"`
	// OIDCIssuerURL corresponds to the "oidc_issuer_url" API field.
	OIDCIssuerURL string `json:"oidc_issuer_url,omitempty"`
	// ResolvedAt corresponds to the "resolved_at" API field.
	ResolvedAt string `json:"resolved_at,omitempty"`
	// ResolvedJWKS corresponds to the "resolved_jwks" API field.
	ResolvedJWKS json.RawMessage `json:"resolved_jwks,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

ThirdPartyAuth represents the ThirdPartyAuth_Output payload in the Supabase Management API.

**Campos:**

- `CustomJWKS` (`json.RawMessage`) — tag ``json:"custom_jwks,omitempty"``: CustomJWKS is deprecated: has no effect. Signing keys are only resolved from `jwks_url` or `oidc_issuer_url`.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `InsertedAt` (`string`) — tag ``json:"inserted_at"``: InsertedAt corresponds to the "inserted_at" API field.
- `JWKSURL` (`string`) — tag ``json:"jwks_url,omitempty"``: JWKSURL corresponds to the "jwks_url" API field.
- `OIDCIssuerURL` (`string`) — tag ``json:"oidc_issuer_url,omitempty"``: OIDCIssuerURL corresponds to the "oidc_issuer_url" API field.
- `ResolvedAt` (`string`) — tag ``json:"resolved_at,omitempty"``: ResolvedAt corresponds to the "resolved_at" API field.
- `ResolvedJWKS` (`json.RawMessage`) — tag ``json:"resolved_jwks,omitempty"``: ResolvedJWKS corresponds to the "resolved_jwks" API field.
- `Type` (`string`) — tag ``json:"type"``: Type corresponds to the "type" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x ThirdPartyAuth) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes ThirdPartyAuth merged with any unknown fields preserved in Extra.

```go
func (x *ThirdPartyAuth) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes ThirdPartyAuth while preserving unknown fields in Extra.

#### `type Token` (struct)

```go
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret
	// Expiry is the instant after which the token should no longer be used. A
	// zero value indicates the token has no known expiration.
	Expiry time.Time
}
```

Token represents an OAuth 2.0 access token and its expiration timestamp.

**Campos:**

- `AccessToken` (`Secret`): AccessToken is the bearer token value wrapped in [Secret].
- `Expiry` (`time.Time`): Expiry is the instant after which the token should no longer be used. A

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

#### `type TypescriptResponse` (struct)

```go
type TypescriptResponse struct {
	// Types corresponds to the "types" API field.
	Types string `json:"types"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

TypescriptResponse represents the TypescriptResponse_Output payload in the Supabase Management API.

**Campos:**

- `Types` (`string`) — tag ``json:"types"``: Types corresponds to the "types" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x TypescriptResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes TypescriptResponse merged with any unknown fields preserved in Extra.

```go
func (x *TypescriptResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes TypescriptResponse while preserving unknown fields in Extra.

#### `type UndoBody` (struct)

```go
type UndoBody struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}
```

UndoBody represents the V1UndoBody payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.

#### `type UpdateAPIKeyBody` (struct)

```go
type UpdateAPIKeyBody struct {
	// Description corresponds to the "description" API field.
	Description *string `json:"description,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// SecretJWTTemplate corresponds to the "secret_jwt_template" API field.
	SecretJWTTemplate map[string]json.RawMessage `json:"secret_jwt_template,omitempty"`
}
```

UpdateAPIKeyBody represents the UpdateApiKeyBody payload in the Supabase Management API.

**Campos:**

- `Description` (`*string`) — tag ``json:"description,omitempty"``: Description corresponds to the "description" API field.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `SecretJWTTemplate` (`map[string]json.RawMessage`) — tag ``json:"secret_jwt_template,omitempty"``: SecretJWTTemplate corresponds to the "secret_jwt_template" API field.

#### `type UpdateAuthConfigBody` (struct)

```go
type UpdateAuthConfigBody struct {
	// APIMaxRequestDuration corresponds to the "api_max_request_duration" API field.
	APIMaxRequestDuration *int64 `json:"api_max_request_duration,omitempty"`
	// CustomOAUTHEnabled corresponds to the "custom_oauth_enabled" API field.
	CustomOAUTHEnabled *bool `json:"custom_oauth_enabled,omitempty"`
	// DBMaxPoolSize corresponds to the "db_max_pool_size" API field.
	DBMaxPoolSize *int64 `json:"db_max_pool_size,omitempty"`
	// DBMaxPoolSizeUnit corresponds to the "db_max_pool_size_unit" API field.
	DBMaxPoolSizeUnit *string `json:"db_max_pool_size_unit,omitempty"`
	// DisableSignup corresponds to the "disable_signup" API field.
	DisableSignup *bool `json:"disable_signup,omitempty"`
	// ExternalAnonymousUsersEnabled corresponds to the "external_anonymous_users_enabled" API field.
	ExternalAnonymousUsersEnabled *bool `json:"external_anonymous_users_enabled,omitempty"`
	// ExternalAppleAdditionalClientIDS corresponds to the "external_apple_additional_client_ids" API field.
	ExternalAppleAdditionalClientIDS *string `json:"external_apple_additional_client_ids,omitempty"`
	// ExternalAppleClientID corresponds to the "external_apple_client_id" API field.
	ExternalAppleClientID *string `json:"external_apple_client_id,omitempty"`
	// ExternalAppleEmailOptional corresponds to the "external_apple_email_optional" API field.
	ExternalAppleEmailOptional *bool `json:"external_apple_email_optional,omitempty"`
	// ExternalAppleEnabled corresponds to the "external_apple_enabled" API field.
	ExternalAppleEnabled *bool `json:"external_apple_enabled,omitempty"`
	// ExternalAppleSecret corresponds to the "external_apple_secret" API field.
	ExternalAppleSecret Secret `json:"external_apple_secret,omitzero"`
	// ExternalAzureClientID corresponds to the "external_azure_client_id" API field.
	ExternalAzureClientID *string `json:"external_azure_client_id,omitempty"`
	// ExternalAzureEmailOptional corresponds to the "external_azure_email_optional" API field.
	ExternalAzureEmailOptional *bool `json:"external_azure_email_optional,omitempty"`
	// ExternalAzureEnabled corresponds to the "external_azure_enabled" API field.
	ExternalAzureEnabled *bool `json:"external_azure_enabled,omitempty"`
	// ExternalAzureSecret corresponds to the "external_azure_secret" API field.
	ExternalAzureSecret Secret `json:"external_azure_secret,omitzero"`
	// ExternalAzureURL corresponds to the "external_azure_url" API field.
	ExternalAzureURL *string `json:"external_azure_url,omitempty"`
	// ExternalBitbucketClientID corresponds to the "external_bitbucket_client_id" API field.
	ExternalBitbucketClientID *string `json:"external_bitbucket_client_id,omitempty"`
	// ExternalBitbucketEmailOptional corresponds to the "external_bitbucket_email_optional" API field.
	ExternalBitbucketEmailOptional *bool `json:"external_bitbucket_email_optional,omitempty"`
	// ExternalBitbucketEnabled corresponds to the "external_bitbucket_enabled" API field.
	ExternalBitbucketEnabled *bool `json:"external_bitbucket_enabled,omitempty"`
	// ExternalBitbucketSecret corresponds to the "external_bitbucket_secret" API field.
	ExternalBitbucketSecret Secret `json:"external_bitbucket_secret,omitzero"`
	// ExternalDiscordClientID corresponds to the "external_discord_client_id" API field.
	ExternalDiscordClientID *string `json:"external_discord_client_id,omitempty"`
	// ExternalDiscordEmailOptional corresponds to the "external_discord_email_optional" API field.
	ExternalDiscordEmailOptional *bool `json:"external_discord_email_optional,omitempty"`
	// ExternalDiscordEnabled corresponds to the "external_discord_enabled" API field.
	ExternalDiscordEnabled *bool `json:"external_discord_enabled,omitempty"`
	// ExternalDiscordSecret corresponds to the "external_discord_secret" API field.
	ExternalDiscordSecret Secret `json:"external_discord_secret,omitzero"`
	// ExternalEmailEnabled corresponds to the "external_email_enabled" API field.
	ExternalEmailEnabled *bool `json:"external_email_enabled,omitempty"`
	// ExternalEmailMagicLinkDisabled corresponds to the "external_email_magic_link_disabled" API field.
	ExternalEmailMagicLinkDisabled *bool `json:"external_email_magic_link_disabled,omitempty"`
	// ExternalFacebookClientID corresponds to the "external_facebook_client_id" API field.
	ExternalFacebookClientID *string `json:"external_facebook_client_id,omitempty"`
	// ExternalFacebookEmailOptional corresponds to the "external_facebook_email_optional" API field.
	ExternalFacebookEmailOptional *bool `json:"external_facebook_email_optional,omitempty"`
	// ExternalFacebookEnabled corresponds to the "external_facebook_enabled" API field.
	ExternalFacebookEnabled *bool `json:"external_facebook_enabled,omitempty"`
	// ExternalFacebookSecret corresponds to the "external_facebook_secret" API field.
	ExternalFacebookSecret Secret `json:"external_facebook_secret,omitzero"`
	// ExternalFigmaClientID corresponds to the "external_figma_client_id" API field.
	ExternalFigmaClientID *string `json:"external_figma_client_id,omitempty"`
	// ExternalFigmaEmailOptional corresponds to the "external_figma_email_optional" API field.
	ExternalFigmaEmailOptional *bool `json:"external_figma_email_optional,omitempty"`
	// ExternalFigmaEnabled corresponds to the "external_figma_enabled" API field.
	ExternalFigmaEnabled *bool `json:"external_figma_enabled,omitempty"`
	// ExternalFigmaSecret corresponds to the "external_figma_secret" API field.
	ExternalFigmaSecret Secret `json:"external_figma_secret,omitzero"`
	// ExternalGithubClientID corresponds to the "external_github_client_id" API field.
	ExternalGithubClientID *string `json:"external_github_client_id,omitempty"`
	// ExternalGithubEmailOptional corresponds to the "external_github_email_optional" API field.
	ExternalGithubEmailOptional *bool `json:"external_github_email_optional,omitempty"`
	// ExternalGithubEnabled corresponds to the "external_github_enabled" API field.
	ExternalGithubEnabled *bool `json:"external_github_enabled,omitempty"`
	// ExternalGithubSecret corresponds to the "external_github_secret" API field.
	ExternalGithubSecret Secret `json:"external_github_secret,omitzero"`
	// ExternalGitlabClientID corresponds to the "external_gitlab_client_id" API field.
	ExternalGitlabClientID *string `json:"external_gitlab_client_id,omitempty"`
	// ExternalGitlabEmailOptional corresponds to the "external_gitlab_email_optional" API field.
	ExternalGitlabEmailOptional *bool `json:"external_gitlab_email_optional,omitempty"`
	// ExternalGitlabEnabled corresponds to the "external_gitlab_enabled" API field.
	ExternalGitlabEnabled *bool `json:"external_gitlab_enabled,omitempty"`
	// ExternalGitlabSecret corresponds to the "external_gitlab_secret" API field.
	ExternalGitlabSecret Secret `json:"external_gitlab_secret,omitzero"`
	// ExternalGitlabURL corresponds to the "external_gitlab_url" API field.
	ExternalGitlabURL *string `json:"external_gitlab_url,omitempty"`
	// ExternalGoogleAdditionalClientIDS corresponds to the "external_google_additional_client_ids" API field.
	ExternalGoogleAdditionalClientIDS *string `json:"external_google_additional_client_ids,omitempty"`
	// ExternalGoogleClientID corresponds to the "external_google_client_id" API field.
	ExternalGoogleClientID *string `json:"external_google_client_id,omitempty"`
	// ExternalGoogleEmailOptional corresponds to the "external_google_email_optional" API field.
	ExternalGoogleEmailOptional *bool `json:"external_google_email_optional,omitempty"`
	// ExternalGoogleEnabled corresponds to the "external_google_enabled" API field.
	ExternalGoogleEnabled *bool `json:"external_google_enabled,omitempty"`
	// ExternalGoogleSecret corresponds to the "external_google_secret" API field.
	ExternalGoogleSecret Secret `json:"external_google_secret,omitzero"`
	// ExternalGoogleSkipNonceCheck corresponds to the "external_google_skip_nonce_check" API field.
	ExternalGoogleSkipNonceCheck *bool `json:"external_google_skip_nonce_check,omitempty"`
	// ExternalKakaoClientID corresponds to the "external_kakao_client_id" API field.
	ExternalKakaoClientID *string `json:"external_kakao_client_id,omitempty"`
	// ExternalKakaoEmailOptional corresponds to the "external_kakao_email_optional" API field.
	ExternalKakaoEmailOptional *bool `json:"external_kakao_email_optional,omitempty"`
	// ExternalKakaoEnabled corresponds to the "external_kakao_enabled" API field.
	ExternalKakaoEnabled *bool `json:"external_kakao_enabled,omitempty"`
	// ExternalKakaoSecret corresponds to the "external_kakao_secret" API field.
	ExternalKakaoSecret Secret `json:"external_kakao_secret,omitzero"`
	// ExternalKeycloakClientID corresponds to the "external_keycloak_client_id" API field.
	ExternalKeycloakClientID *string `json:"external_keycloak_client_id,omitempty"`
	// ExternalKeycloakEmailOptional corresponds to the "external_keycloak_email_optional" API field.
	ExternalKeycloakEmailOptional *bool `json:"external_keycloak_email_optional,omitempty"`
	// ExternalKeycloakEnabled corresponds to the "external_keycloak_enabled" API field.
	ExternalKeycloakEnabled *bool `json:"external_keycloak_enabled,omitempty"`
	// ExternalKeycloakSecret corresponds to the "external_keycloak_secret" API field.
	ExternalKeycloakSecret Secret `json:"external_keycloak_secret,omitzero"`
	// ExternalKeycloakURL corresponds to the "external_keycloak_url" API field.
	ExternalKeycloakURL *string `json:"external_keycloak_url,omitempty"`
	// ExternalLinkedinOIDCClientID corresponds to the "external_linkedin_oidc_client_id" API field.
	ExternalLinkedinOIDCClientID *string `json:"external_linkedin_oidc_client_id,omitempty"`
	// ExternalLinkedinOIDCEmailOptional corresponds to the "external_linkedin_oidc_email_optional" API field.
	ExternalLinkedinOIDCEmailOptional *bool `json:"external_linkedin_oidc_email_optional,omitempty"`
	// ExternalLinkedinOIDCEnabled corresponds to the "external_linkedin_oidc_enabled" API field.
	ExternalLinkedinOIDCEnabled *bool `json:"external_linkedin_oidc_enabled,omitempty"`
	// ExternalLinkedinOIDCSecret corresponds to the "external_linkedin_oidc_secret" API field.
	ExternalLinkedinOIDCSecret Secret `json:"external_linkedin_oidc_secret,omitzero"`
	// ExternalNotionClientID corresponds to the "external_notion_client_id" API field.
	ExternalNotionClientID *string `json:"external_notion_client_id,omitempty"`
	// ExternalNotionEmailOptional corresponds to the "external_notion_email_optional" API field.
	ExternalNotionEmailOptional *bool `json:"external_notion_email_optional,omitempty"`
	// ExternalNotionEnabled corresponds to the "external_notion_enabled" API field.
	ExternalNotionEnabled *bool `json:"external_notion_enabled,omitempty"`
	// ExternalNotionSecret corresponds to the "external_notion_secret" API field.
	ExternalNotionSecret Secret `json:"external_notion_secret,omitzero"`
	// ExternalPhoneEnabled corresponds to the "external_phone_enabled" API field.
	ExternalPhoneEnabled *bool `json:"external_phone_enabled,omitempty"`
	// ExternalSlackClientID corresponds to the "external_slack_client_id" API field.
	ExternalSlackClientID *string `json:"external_slack_client_id,omitempty"`
	// ExternalSlackEmailOptional corresponds to the "external_slack_email_optional" API field.
	ExternalSlackEmailOptional *bool `json:"external_slack_email_optional,omitempty"`
	// ExternalSlackEnabled corresponds to the "external_slack_enabled" API field.
	ExternalSlackEnabled *bool `json:"external_slack_enabled,omitempty"`
	// ExternalSlackOIDCClientID corresponds to the "external_slack_oidc_client_id" API field.
	ExternalSlackOIDCClientID *string `json:"external_slack_oidc_client_id,omitempty"`
	// ExternalSlackOIDCEmailOptional corresponds to the "external_slack_oidc_email_optional" API field.
	ExternalSlackOIDCEmailOptional *bool `json:"external_slack_oidc_email_optional,omitempty"`
	// ExternalSlackOIDCEnabled corresponds to the "external_slack_oidc_enabled" API field.
	ExternalSlackOIDCEnabled *bool `json:"external_slack_oidc_enabled,omitempty"`
	// ExternalSlackOIDCSecret corresponds to the "external_slack_oidc_secret" API field.
	ExternalSlackOIDCSecret Secret `json:"external_slack_oidc_secret,omitzero"`
	// ExternalSlackSecret corresponds to the "external_slack_secret" API field.
	ExternalSlackSecret Secret `json:"external_slack_secret,omitzero"`
	// ExternalSpotifyClientID corresponds to the "external_spotify_client_id" API field.
	ExternalSpotifyClientID *string `json:"external_spotify_client_id,omitempty"`
	// ExternalSpotifyEmailOptional corresponds to the "external_spotify_email_optional" API field.
	ExternalSpotifyEmailOptional *bool `json:"external_spotify_email_optional,omitempty"`
	// ExternalSpotifyEnabled corresponds to the "external_spotify_enabled" API field.
	ExternalSpotifyEnabled *bool `json:"external_spotify_enabled,omitempty"`
	// ExternalSpotifySecret corresponds to the "external_spotify_secret" API field.
	ExternalSpotifySecret Secret `json:"external_spotify_secret,omitzero"`
	// ExternalTwitchClientID corresponds to the "external_twitch_client_id" API field.
	ExternalTwitchClientID *string `json:"external_twitch_client_id,omitempty"`
	// ExternalTwitchEmailOptional corresponds to the "external_twitch_email_optional" API field.
	ExternalTwitchEmailOptional *bool `json:"external_twitch_email_optional,omitempty"`
	// ExternalTwitchEnabled corresponds to the "external_twitch_enabled" API field.
	ExternalTwitchEnabled *bool `json:"external_twitch_enabled,omitempty"`
	// ExternalTwitchSecret corresponds to the "external_twitch_secret" API field.
	ExternalTwitchSecret Secret `json:"external_twitch_secret,omitzero"`
	// ExternalTwitterClientID corresponds to the "external_twitter_client_id" API field.
	ExternalTwitterClientID *string `json:"external_twitter_client_id,omitempty"`
	// ExternalTwitterEmailOptional corresponds to the "external_twitter_email_optional" API field.
	ExternalTwitterEmailOptional *bool `json:"external_twitter_email_optional,omitempty"`
	// ExternalTwitterEnabled corresponds to the "external_twitter_enabled" API field.
	ExternalTwitterEnabled *bool `json:"external_twitter_enabled,omitempty"`
	// ExternalTwitterSecret corresponds to the "external_twitter_secret" API field.
	ExternalTwitterSecret Secret `json:"external_twitter_secret,omitzero"`
	// ExternalWeb3EthereumEnabled corresponds to the "external_web3_ethereum_enabled" API field.
	ExternalWeb3EthereumEnabled *bool `json:"external_web3_ethereum_enabled,omitempty"`
	// ExternalWeb3SolanaEnabled corresponds to the "external_web3_solana_enabled" API field.
	ExternalWeb3SolanaEnabled *bool `json:"external_web3_solana_enabled,omitempty"`
	// ExternalWorkosClientID corresponds to the "external_workos_client_id" API field.
	ExternalWorkosClientID *string `json:"external_workos_client_id,omitempty"`
	// ExternalWorkosEnabled corresponds to the "external_workos_enabled" API field.
	ExternalWorkosEnabled *bool `json:"external_workos_enabled,omitempty"`
	// ExternalWorkosSecret corresponds to the "external_workos_secret" API field.
	ExternalWorkosSecret Secret `json:"external_workos_secret,omitzero"`
	// ExternalWorkosURL corresponds to the "external_workos_url" API field.
	ExternalWorkosURL *string `json:"external_workos_url,omitempty"`
	// ExternalXClientID corresponds to the "external_x_client_id" API field.
	ExternalXClientID *string `json:"external_x_client_id,omitempty"`
	// ExternalXEmailOptional corresponds to the "external_x_email_optional" API field.
	ExternalXEmailOptional *bool `json:"external_x_email_optional,omitempty"`
	// ExternalXEnabled corresponds to the "external_x_enabled" API field.
	ExternalXEnabled *bool `json:"external_x_enabled,omitempty"`
	// ExternalXSecret corresponds to the "external_x_secret" API field.
	ExternalXSecret Secret `json:"external_x_secret,omitzero"`
	// ExternalZoomClientID corresponds to the "external_zoom_client_id" API field.
	ExternalZoomClientID *string `json:"external_zoom_client_id,omitempty"`
	// ExternalZoomEmailOptional corresponds to the "external_zoom_email_optional" API field.
	ExternalZoomEmailOptional *bool `json:"external_zoom_email_optional,omitempty"`
	// ExternalZoomEnabled corresponds to the "external_zoom_enabled" API field.
	ExternalZoomEnabled *bool `json:"external_zoom_enabled,omitempty"`
	// ExternalZoomSecret corresponds to the "external_zoom_secret" API field.
	ExternalZoomSecret Secret `json:"external_zoom_secret,omitzero"`
	// HookAfterUserCreatedEnabled corresponds to the "hook_after_user_created_enabled" API field.
	HookAfterUserCreatedEnabled *bool `json:"hook_after_user_created_enabled,omitempty"`
	// HookAfterUserCreatedSecrets corresponds to the "hook_after_user_created_secrets" API field.
	HookAfterUserCreatedSecrets Secret `json:"hook_after_user_created_secrets,omitzero"`
	// HookAfterUserCreatedURI corresponds to the "hook_after_user_created_uri" API field.
	HookAfterUserCreatedURI *string `json:"hook_after_user_created_uri,omitempty"`
	// HookBeforeUserCreatedEnabled corresponds to the "hook_before_user_created_enabled" API field.
	HookBeforeUserCreatedEnabled *bool `json:"hook_before_user_created_enabled,omitempty"`
	// HookBeforeUserCreatedSecrets corresponds to the "hook_before_user_created_secrets" API field.
	HookBeforeUserCreatedSecrets Secret `json:"hook_before_user_created_secrets,omitzero"`
	// HookBeforeUserCreatedURI corresponds to the "hook_before_user_created_uri" API field.
	HookBeforeUserCreatedURI *string `json:"hook_before_user_created_uri,omitempty"`
	// HookCustomAccessTokenEnabled corresponds to the "hook_custom_access_token_enabled" API field.
	HookCustomAccessTokenEnabled *bool `json:"hook_custom_access_token_enabled,omitempty"`
	// HookCustomAccessTokenSecrets corresponds to the "hook_custom_access_token_secrets" API field.
	HookCustomAccessTokenSecrets Secret `json:"hook_custom_access_token_secrets,omitzero"`
	// HookCustomAccessTokenURI corresponds to the "hook_custom_access_token_uri" API field.
	HookCustomAccessTokenURI *string `json:"hook_custom_access_token_uri,omitempty"`
	// HookMFAVerificationAttemptEnabled corresponds to the "hook_mfa_verification_attempt_enabled" API field.
	HookMFAVerificationAttemptEnabled *bool `json:"hook_mfa_verification_attempt_enabled,omitempty"`
	// HookMFAVerificationAttemptSecrets corresponds to the "hook_mfa_verification_attempt_secrets" API field.
	HookMFAVerificationAttemptSecrets Secret `json:"hook_mfa_verification_attempt_secrets,omitzero"`
	// HookMFAVerificationAttemptURI corresponds to the "hook_mfa_verification_attempt_uri" API field.
	HookMFAVerificationAttemptURI *string `json:"hook_mfa_verification_attempt_uri,omitempty"`
	// HookPasswordVerificationAttemptEnabled corresponds to the "hook_password_verification_attempt_enabled" API field.
	HookPasswordVerificationAttemptEnabled *bool `json:"hook_password_verification_attempt_enabled,omitempty"`
	// HookPasswordVerificationAttemptSecrets corresponds to the "hook_password_verification_attempt_secrets" API field.
	HookPasswordVerificationAttemptSecrets Secret `json:"hook_password_verification_attempt_secrets,omitzero"`
	// HookPasswordVerificationAttemptURI corresponds to the "hook_password_verification_attempt_uri" API field.
	HookPasswordVerificationAttemptURI *string `json:"hook_password_verification_attempt_uri,omitempty"`
	// HookSendEmailEnabled corresponds to the "hook_send_email_enabled" API field.
	HookSendEmailEnabled *bool `json:"hook_send_email_enabled,omitempty"`
	// HookSendEmailSecrets corresponds to the "hook_send_email_secrets" API field.
	HookSendEmailSecrets Secret `json:"hook_send_email_secrets,omitzero"`
	// HookSendEmailURI corresponds to the "hook_send_email_uri" API field.
	HookSendEmailURI *string `json:"hook_send_email_uri,omitempty"`
	// HookSendSMSEnabled corresponds to the "hook_send_sms_enabled" API field.
	HookSendSMSEnabled *bool `json:"hook_send_sms_enabled,omitempty"`
	// HookSendSMSSecrets corresponds to the "hook_send_sms_secrets" API field.
	HookSendSMSSecrets Secret `json:"hook_send_sms_secrets,omitzero"`
	// HookSendSMSURI corresponds to the "hook_send_sms_uri" API field.
	HookSendSMSURI *string `json:"hook_send_sms_uri,omitempty"`
	// JWTExp corresponds to the "jwt_exp" API field.
	JWTExp *int64 `json:"jwt_exp,omitempty"`
	// MailerAllowUnverifiedEmailSignIns corresponds to the "mailer_allow_unverified_email_sign_ins" API field.
	MailerAllowUnverifiedEmailSignIns *bool `json:"mailer_allow_unverified_email_sign_ins,omitempty"`
	// MailerAutoconfirm corresponds to the "mailer_autoconfirm" API field.
	MailerAutoconfirm *bool `json:"mailer_autoconfirm,omitempty"`
	// MailerNotificationsEmailChangedEnabled corresponds to the "mailer_notifications_email_changed_enabled" API field.
	MailerNotificationsEmailChangedEnabled *bool `json:"mailer_notifications_email_changed_enabled,omitempty"`
	// MailerNotificationsIdentityLinkedEnabled corresponds to the "mailer_notifications_identity_linked_enabled" API field.
	MailerNotificationsIdentityLinkedEnabled *bool `json:"mailer_notifications_identity_linked_enabled,omitempty"`
	// MailerNotificationsIdentityUnlinkedEnabled corresponds to the "mailer_notifications_identity_unlinked_enabled" API field.
	MailerNotificationsIdentityUnlinkedEnabled *bool `json:"mailer_notifications_identity_unlinked_enabled,omitempty"`
	// MailerNotificationsMFAFactorEnrolledEnabled corresponds to the "mailer_notifications_mfa_factor_enrolled_enabled" API field.
	MailerNotificationsMFAFactorEnrolledEnabled *bool `json:"mailer_notifications_mfa_factor_enrolled_enabled,omitempty"`
	// MailerNotificationsMFAFactorUnenrolledEnabled corresponds to the "mailer_notifications_mfa_factor_unenrolled_enabled" API field.
	MailerNotificationsMFAFactorUnenrolledEnabled *bool `json:"mailer_notifications_mfa_factor_unenrolled_enabled,omitempty"`
	// MailerNotificationsPasswordChangedEnabled corresponds to the "mailer_notifications_password_changed_enabled" API field.
	MailerNotificationsPasswordChangedEnabled *bool `json:"mailer_notifications_password_changed_enabled,omitempty"`
	// MailerNotificationsPhoneChangedEnabled corresponds to the "mailer_notifications_phone_changed_enabled" API field.
	MailerNotificationsPhoneChangedEnabled *bool `json:"mailer_notifications_phone_changed_enabled,omitempty"`
	// MailerOTPExp corresponds to the "mailer_otp_exp" API field.
	MailerOTPExp *int64 `json:"mailer_otp_exp,omitempty"`
	// MailerOTPLength corresponds to the "mailer_otp_length" API field.
	MailerOTPLength *int64 `json:"mailer_otp_length,omitempty"`
	// MailerSecureEmailChangeEnabled corresponds to the "mailer_secure_email_change_enabled" API field.
	MailerSecureEmailChangeEnabled *bool `json:"mailer_secure_email_change_enabled,omitempty"`
	// MailerSubjectsConfirmation corresponds to the "mailer_subjects_confirmation" API field.
	MailerSubjectsConfirmation *string `json:"mailer_subjects_confirmation,omitempty"`
	// MailerSubjectsEmailChange corresponds to the "mailer_subjects_email_change" API field.
	MailerSubjectsEmailChange *string `json:"mailer_subjects_email_change,omitempty"`
	// MailerSubjectsEmailChangedNotification corresponds to the "mailer_subjects_email_changed_notification" API field.
	MailerSubjectsEmailChangedNotification *string `json:"mailer_subjects_email_changed_notification,omitempty"`
	// MailerSubjectsIdentityLinkedNotification corresponds to the "mailer_subjects_identity_linked_notification" API field.
	MailerSubjectsIdentityLinkedNotification *string `json:"mailer_subjects_identity_linked_notification,omitempty"`
	// MailerSubjectsIdentityUnlinkedNotification corresponds to the "mailer_subjects_identity_unlinked_notification" API field.
	MailerSubjectsIdentityUnlinkedNotification *string `json:"mailer_subjects_identity_unlinked_notification,omitempty"`
	// MailerSubjectsInvite corresponds to the "mailer_subjects_invite" API field.
	MailerSubjectsInvite *string `json:"mailer_subjects_invite,omitempty"`
	// MailerSubjectsMagicLink corresponds to the "mailer_subjects_magic_link" API field.
	MailerSubjectsMagicLink *string `json:"mailer_subjects_magic_link,omitempty"`
	// MailerSubjectsMFAFactorEnrolledNotification corresponds to the "mailer_subjects_mfa_factor_enrolled_notification" API field.
	MailerSubjectsMFAFactorEnrolledNotification *string `json:"mailer_subjects_mfa_factor_enrolled_notification,omitempty"`
	// MailerSubjectsMFAFactorUnenrolledNotification corresponds to the "mailer_subjects_mfa_factor_unenrolled_notification" API field.
	MailerSubjectsMFAFactorUnenrolledNotification *string `json:"mailer_subjects_mfa_factor_unenrolled_notification,omitempty"`
	// MailerSubjectsPasswordChangedNotification corresponds to the "mailer_subjects_password_changed_notification" API field.
	MailerSubjectsPasswordChangedNotification *string `json:"mailer_subjects_password_changed_notification,omitempty"`
	// MailerSubjectsPhoneChangedNotification corresponds to the "mailer_subjects_phone_changed_notification" API field.
	MailerSubjectsPhoneChangedNotification *string `json:"mailer_subjects_phone_changed_notification,omitempty"`
	// MailerSubjectsReauthentication corresponds to the "mailer_subjects_reauthentication" API field.
	MailerSubjectsReauthentication *string `json:"mailer_subjects_reauthentication,omitempty"`
	// MailerSubjectsRecovery corresponds to the "mailer_subjects_recovery" API field.
	MailerSubjectsRecovery *string `json:"mailer_subjects_recovery,omitempty"`
	// MailerTemplatesConfirmationContent corresponds to the "mailer_templates_confirmation_content" API field.
	MailerTemplatesConfirmationContent *string `json:"mailer_templates_confirmation_content,omitempty"`
	// MailerTemplatesEmailChangeContent corresponds to the "mailer_templates_email_change_content" API field.
	MailerTemplatesEmailChangeContent *string `json:"mailer_templates_email_change_content,omitempty"`
	// MailerTemplatesEmailChangedNotificationContent corresponds to the "mailer_templates_email_changed_notification_content" API field.
	MailerTemplatesEmailChangedNotificationContent *string `json:"mailer_templates_email_changed_notification_content,omitempty"`
	// MailerTemplatesIdentityLinkedNotificationContent corresponds to the "mailer_templates_identity_linked_notification_content" API field.
	MailerTemplatesIdentityLinkedNotificationContent *string `json:"mailer_templates_identity_linked_notification_content,omitempty"`
	// MailerTemplatesIdentityUnlinkedNotificationContent corresponds to the "mailer_templates_identity_unlinked_notification_content" API field.
	MailerTemplatesIdentityUnlinkedNotificationContent *string `json:"mailer_templates_identity_unlinked_notification_content,omitempty"`
	// MailerTemplatesInviteContent corresponds to the "mailer_templates_invite_content" API field.
	MailerTemplatesInviteContent *string `json:"mailer_templates_invite_content,omitempty"`
	// MailerTemplatesMagicLinkContent corresponds to the "mailer_templates_magic_link_content" API field.
	MailerTemplatesMagicLinkContent *string `json:"mailer_templates_magic_link_content,omitempty"`
	// MailerTemplatesMFAFactorEnrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_enrolled_notification_content" API field.
	MailerTemplatesMFAFactorEnrolledNotificationContent *string `json:"mailer_templates_mfa_factor_enrolled_notification_content,omitempty"`
	// MailerTemplatesMFAFactorUnenrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_unenrolled_notification_content" API field.
	MailerTemplatesMFAFactorUnenrolledNotificationContent *string `json:"mailer_templates_mfa_factor_unenrolled_notification_content,omitempty"`
	// MailerTemplatesPasswordChangedNotificationContent corresponds to the "mailer_templates_password_changed_notification_content" API field.
	MailerTemplatesPasswordChangedNotificationContent *string `json:"mailer_templates_password_changed_notification_content,omitempty"`
	// MailerTemplatesPhoneChangedNotificationContent corresponds to the "mailer_templates_phone_changed_notification_content" API field.
	MailerTemplatesPhoneChangedNotificationContent *string `json:"mailer_templates_phone_changed_notification_content,omitempty"`
	// MailerTemplatesReauthenticationContent corresponds to the "mailer_templates_reauthentication_content" API field.
	MailerTemplatesReauthenticationContent *string `json:"mailer_templates_reauthentication_content,omitempty"`
	// MailerTemplatesRecoveryContent corresponds to the "mailer_templates_recovery_content" API field.
	MailerTemplatesRecoveryContent *string `json:"mailer_templates_recovery_content,omitempty"`
	// MFAMaxEnrolledFactors corresponds to the "mfa_max_enrolled_factors" API field.
	MFAMaxEnrolledFactors *int64 `json:"mfa_max_enrolled_factors,omitempty"`
	// MFAPhoneEnrollEnabled corresponds to the "mfa_phone_enroll_enabled" API field.
	MFAPhoneEnrollEnabled *bool `json:"mfa_phone_enroll_enabled,omitempty"`
	// MFAPhoneMaxFrequency corresponds to the "mfa_phone_max_frequency" API field.
	MFAPhoneMaxFrequency *int64 `json:"mfa_phone_max_frequency,omitempty"`
	// MFAPhoneOTPLength corresponds to the "mfa_phone_otp_length" API field.
	MFAPhoneOTPLength *int64 `json:"mfa_phone_otp_length,omitempty"`
	// MFAPhoneTemplate corresponds to the "mfa_phone_template" API field.
	MFAPhoneTemplate *string `json:"mfa_phone_template,omitempty"`
	// MFAPhoneVerifyEnabled corresponds to the "mfa_phone_verify_enabled" API field.
	MFAPhoneVerifyEnabled *bool `json:"mfa_phone_verify_enabled,omitempty"`
	// MFATOTPEnrollEnabled corresponds to the "mfa_totp_enroll_enabled" API field.
	MFATOTPEnrollEnabled *bool `json:"mfa_totp_enroll_enabled,omitempty"`
	// MFATOTPVerifyEnabled corresponds to the "mfa_totp_verify_enabled" API field.
	MFATOTPVerifyEnabled *bool `json:"mfa_totp_verify_enabled,omitempty"`
	// MFAWebAuthnEnrollEnabled corresponds to the "mfa_web_authn_enroll_enabled" API field.
	MFAWebAuthnEnrollEnabled *bool `json:"mfa_web_authn_enroll_enabled,omitempty"`
	// MFAWebAuthnVerifyEnabled corresponds to the "mfa_web_authn_verify_enabled" API field.
	MFAWebAuthnVerifyEnabled *bool `json:"mfa_web_authn_verify_enabled,omitempty"`
	// NimbusOAUTHClientID corresponds to the "nimbus_oauth_client_id" API field.
	NimbusOAUTHClientID *string `json:"nimbus_oauth_client_id,omitempty"`
	// NimbusOAUTHClientSecret corresponds to the "nimbus_oauth_client_secret" API field.
	NimbusOAUTHClientSecret Secret `json:"nimbus_oauth_client_secret,omitzero"`
	// OAUTHServerAllowDynamicRegistration corresponds to the "oauth_server_allow_dynamic_registration" API field.
	OAUTHServerAllowDynamicRegistration *bool `json:"oauth_server_allow_dynamic_registration,omitempty"`
	// OAUTHServerAuthorizationPath corresponds to the "oauth_server_authorization_path" API field.
	OAUTHServerAuthorizationPath *string `json:"oauth_server_authorization_path,omitempty"`
	// OAUTHServerEnabled corresponds to the "oauth_server_enabled" API field.
	OAUTHServerEnabled *bool `json:"oauth_server_enabled,omitempty"`
	// PasskeyEnabled corresponds to the "passkey_enabled" API field.
	PasskeyEnabled *bool `json:"passkey_enabled,omitempty"`
	// PasswordHibpEnabled corresponds to the "password_hibp_enabled" API field.
	PasswordHibpEnabled *bool `json:"password_hibp_enabled,omitempty"`
	// PasswordMinLength corresponds to the "password_min_length" API field.
	PasswordMinLength *int64 `json:"password_min_length,omitempty"`
	// PasswordRequiredCharacters corresponds to the "password_required_characters" API field.
	PasswordRequiredCharacters *string `json:"password_required_characters,omitempty"`
	// RateLimitAnonymousUsers corresponds to the "rate_limit_anonymous_users" API field.
	RateLimitAnonymousUsers *int64 `json:"rate_limit_anonymous_users,omitempty"`
	// RateLimitEmailSent corresponds to the "rate_limit_email_sent" API field.
	RateLimitEmailSent *int64 `json:"rate_limit_email_sent,omitempty"`
	// RateLimitOTP corresponds to the "rate_limit_otp" API field.
	RateLimitOTP *int64 `json:"rate_limit_otp,omitempty"`
	// RateLimitSMSSent corresponds to the "rate_limit_sms_sent" API field.
	RateLimitSMSSent *int64 `json:"rate_limit_sms_sent,omitempty"`
	// RateLimitTokenRefresh corresponds to the "rate_limit_token_refresh" API field.
	RateLimitTokenRefresh *int64 `json:"rate_limit_token_refresh,omitempty"`
	// RateLimitVerify corresponds to the "rate_limit_verify" API field.
	RateLimitVerify *int64 `json:"rate_limit_verify,omitempty"`
	// RateLimitWeb3 corresponds to the "rate_limit_web3" API field.
	RateLimitWeb3 *int64 `json:"rate_limit_web3,omitempty"`
	// RefreshTokenRotationEnabled corresponds to the "refresh_token_rotation_enabled" API field.
	RefreshTokenRotationEnabled *bool `json:"refresh_token_rotation_enabled,omitempty"`
	// SAMLEnabled corresponds to the "saml_enabled" API field.
	SAMLEnabled *bool `json:"saml_enabled,omitempty"`
	// SAMLExternalURL corresponds to the "saml_external_url" API field.
	SAMLExternalURL *string `json:"saml_external_url,omitempty"`
	// SecurityCaptchaEnabled corresponds to the "security_captcha_enabled" API field.
	SecurityCaptchaEnabled *bool `json:"security_captcha_enabled,omitempty"`
	// SecurityCaptchaProvider corresponds to the "security_captcha_provider" API field.
	SecurityCaptchaProvider *string `json:"security_captcha_provider,omitempty"`
	// SecurityCaptchaSecret corresponds to the "security_captcha_secret" API field.
	SecurityCaptchaSecret Secret `json:"security_captcha_secret,omitzero"`
	// SecurityManualLinkingEnabled corresponds to the "security_manual_linking_enabled" API field.
	SecurityManualLinkingEnabled *bool `json:"security_manual_linking_enabled,omitempty"`
	// SecurityRefreshTokenReuseInterval is refresh token reuse interval in seconds. Maximum 300 seconds (5 minutes).
	SecurityRefreshTokenReuseInterval *int64 `json:"security_refresh_token_reuse_interval,omitempty"`
	// SecuritySbForwardedForEnabled corresponds to the "security_sb_forwarded_for_enabled" API field.
	SecuritySbForwardedForEnabled *bool `json:"security_sb_forwarded_for_enabled,omitempty"`
	// SecurityUpdatePasswordRequireCurrentPassword is require the user's current password when updating their password.
	SecurityUpdatePasswordRequireCurrentPassword *bool `json:"security_update_password_require_current_password,omitempty"`
	// SecurityUpdatePasswordRequireReauthentication corresponds to the "security_update_password_require_reauthentication" API field.
	SecurityUpdatePasswordRequireReauthentication *bool `json:"security_update_password_require_reauthentication,omitempty"`
	// SessionsInactivityTimeout is session inactivity timeout in hours. Maximum 8760 hours (1 year).
	SessionsInactivityTimeout *float64 `json:"sessions_inactivity_timeout,omitempty"`
	// SessionsSinglePerUser corresponds to the "sessions_single_per_user" API field.
	SessionsSinglePerUser *bool `json:"sessions_single_per_user,omitempty"`
	// SessionsTags corresponds to the "sessions_tags" API field.
	SessionsTags *string `json:"sessions_tags,omitempty"`
	// SessionsTimebox is session timebox in hours. Maximum 8760 hours (1 year).
	SessionsTimebox *float64 `json:"sessions_timebox,omitempty"`
	// SiteURL corresponds to the "site_url" API field.
	SiteURL *string `json:"site_url,omitempty"`
	// SMSAutoconfirm corresponds to the "sms_autoconfirm" API field.
	SMSAutoconfirm *bool `json:"sms_autoconfirm,omitempty"`
	// SMSMaxFrequency corresponds to the "sms_max_frequency" API field.
	SMSMaxFrequency *int64 `json:"sms_max_frequency,omitempty"`
	// SMSMessagebirdAccessKey corresponds to the "sms_messagebird_access_key" API field.
	SMSMessagebirdAccessKey Secret `json:"sms_messagebird_access_key,omitzero"`
	// SMSMessagebirdOriginator corresponds to the "sms_messagebird_originator" API field.
	SMSMessagebirdOriginator *string `json:"sms_messagebird_originator,omitempty"`
	// SMSOTPExp corresponds to the "sms_otp_exp" API field.
	SMSOTPExp *int64 `json:"sms_otp_exp,omitempty"`
	// SMSOTPLength corresponds to the "sms_otp_length" API field.
	SMSOTPLength *int64 `json:"sms_otp_length,omitempty"`
	// SMSProvider corresponds to the "sms_provider" API field.
	SMSProvider *string `json:"sms_provider,omitempty"`
	// SMSTemplate corresponds to the "sms_template" API field.
	SMSTemplate *string `json:"sms_template,omitempty"`
	// SMSTestOTP corresponds to the "sms_test_otp" API field.
	SMSTestOTP *string `json:"sms_test_otp,omitempty"`
	// SMSTestOTPValidUntil corresponds to the "sms_test_otp_valid_until" API field.
	SMSTestOTPValidUntil *string `json:"sms_test_otp_valid_until,omitempty"`
	// SMSTextlocalAPIKey corresponds to the "sms_textlocal_api_key" API field.
	SMSTextlocalAPIKey Secret `json:"sms_textlocal_api_key,omitzero"`
	// SMSTextlocalSender corresponds to the "sms_textlocal_sender" API field.
	SMSTextlocalSender *string `json:"sms_textlocal_sender,omitempty"`
	// SMSTwilioAccountSid corresponds to the "sms_twilio_account_sid" API field.
	SMSTwilioAccountSid *string `json:"sms_twilio_account_sid,omitempty"`
	// SMSTwilioAuthToken corresponds to the "sms_twilio_auth_token" API field.
	SMSTwilioAuthToken Secret `json:"sms_twilio_auth_token,omitzero"`
	// SMSTwilioContentSid corresponds to the "sms_twilio_content_sid" API field.
	SMSTwilioContentSid *string `json:"sms_twilio_content_sid,omitempty"`
	// SMSTwilioMessageServiceSid corresponds to the "sms_twilio_message_service_sid" API field.
	SMSTwilioMessageServiceSid *string `json:"sms_twilio_message_service_sid,omitempty"`
	// SMSTwilioVerifyAccountSid corresponds to the "sms_twilio_verify_account_sid" API field.
	SMSTwilioVerifyAccountSid *string `json:"sms_twilio_verify_account_sid,omitempty"`
	// SMSTwilioVerifyAuthToken corresponds to the "sms_twilio_verify_auth_token" API field.
	SMSTwilioVerifyAuthToken Secret `json:"sms_twilio_verify_auth_token,omitzero"`
	// SMSTwilioVerifyMessageServiceSid corresponds to the "sms_twilio_verify_message_service_sid" API field.
	SMSTwilioVerifyMessageServiceSid *string `json:"sms_twilio_verify_message_service_sid,omitempty"`
	// SMSVonageAPIKey corresponds to the "sms_vonage_api_key" API field.
	SMSVonageAPIKey Secret `json:"sms_vonage_api_key,omitzero"`
	// SMSVonageAPISecret corresponds to the "sms_vonage_api_secret" API field.
	SMSVonageAPISecret Secret `json:"sms_vonage_api_secret,omitzero"`
	// SMSVonageFrom corresponds to the "sms_vonage_from" API field.
	SMSVonageFrom *string `json:"sms_vonage_from,omitempty"`
	// SMTPAdminEmail corresponds to the "smtp_admin_email" API field.
	SMTPAdminEmail *string `json:"smtp_admin_email,omitempty"`
	// SMTPHost corresponds to the "smtp_host" API field.
	SMTPHost *string `json:"smtp_host,omitempty"`
	// SMTPMaxFrequency corresponds to the "smtp_max_frequency" API field.
	SMTPMaxFrequency *int64 `json:"smtp_max_frequency,omitempty"`
	// SMTPPass corresponds to the "smtp_pass" API field.
	SMTPPass Secret `json:"smtp_pass,omitzero"`
	// SMTPPort corresponds to the "smtp_port" API field.
	SMTPPort *string `json:"smtp_port,omitempty"`
	// SMTPSenderName corresponds to the "smtp_sender_name" API field.
	SMTPSenderName *string `json:"smtp_sender_name,omitempty"`
	// SMTPUser corresponds to the "smtp_user" API field.
	SMTPUser *string `json:"smtp_user,omitempty"`
	// URIAllowList corresponds to the "uri_allow_list" API field.
	URIAllowList *string `json:"uri_allow_list,omitempty"`
	// WebauthnRpDisplayName corresponds to the "webauthn_rp_display_name" API field.
	WebauthnRpDisplayName *string `json:"webauthn_rp_display_name,omitempty"`
	// WebauthnRpID corresponds to the "webauthn_rp_id" API field.
	WebauthnRpID *string `json:"webauthn_rp_id,omitempty"`
	// WebauthnRpOrigins corresponds to the "webauthn_rp_origins" API field.
	WebauthnRpOrigins *string `json:"webauthn_rp_origins,omitempty"`
}
```

UpdateAuthConfigBody represents the UpdateAuthConfigBody payload in the Supabase Management API.

**Campos:**

- `APIMaxRequestDuration` (`*int64`) — tag ``json:"api_max_request_duration,omitempty"``: APIMaxRequestDuration corresponds to the "api_max_request_duration" API field.
- `CustomOAUTHEnabled` (`*bool`) — tag ``json:"custom_oauth_enabled,omitempty"``: CustomOAUTHEnabled corresponds to the "custom_oauth_enabled" API field.
- `DBMaxPoolSize` (`*int64`) — tag ``json:"db_max_pool_size,omitempty"``: DBMaxPoolSize corresponds to the "db_max_pool_size" API field.
- `DBMaxPoolSizeUnit` (`*string`) — tag ``json:"db_max_pool_size_unit,omitempty"``: DBMaxPoolSizeUnit corresponds to the "db_max_pool_size_unit" API field.
- `DisableSignup` (`*bool`) — tag ``json:"disable_signup,omitempty"``: DisableSignup corresponds to the "disable_signup" API field.
- `ExternalAnonymousUsersEnabled` (`*bool`) — tag ``json:"external_anonymous_users_enabled,omitempty"``: ExternalAnonymousUsersEnabled corresponds to the "external_anonymous_users_enabled" API field.
- `ExternalAppleAdditionalClientIDS` (`*string`) — tag ``json:"external_apple_additional_client_ids,omitempty"``: ExternalAppleAdditionalClientIDS corresponds to the "external_apple_additional_client_ids" API field.
- `ExternalAppleClientID` (`*string`) — tag ``json:"external_apple_client_id,omitempty"``: ExternalAppleClientID corresponds to the "external_apple_client_id" API field.
- `ExternalAppleEmailOptional` (`*bool`) — tag ``json:"external_apple_email_optional,omitempty"``: ExternalAppleEmailOptional corresponds to the "external_apple_email_optional" API field.
- `ExternalAppleEnabled` (`*bool`) — tag ``json:"external_apple_enabled,omitempty"``: ExternalAppleEnabled corresponds to the "external_apple_enabled" API field.
- `ExternalAppleSecret` (`Secret`) — tag ``json:"external_apple_secret,omitzero"``: ExternalAppleSecret corresponds to the "external_apple_secret" API field.
- `ExternalAzureClientID` (`*string`) — tag ``json:"external_azure_client_id,omitempty"``: ExternalAzureClientID corresponds to the "external_azure_client_id" API field.
- `ExternalAzureEmailOptional` (`*bool`) — tag ``json:"external_azure_email_optional,omitempty"``: ExternalAzureEmailOptional corresponds to the "external_azure_email_optional" API field.
- `ExternalAzureEnabled` (`*bool`) — tag ``json:"external_azure_enabled,omitempty"``: ExternalAzureEnabled corresponds to the "external_azure_enabled" API field.
- `ExternalAzureSecret` (`Secret`) — tag ``json:"external_azure_secret,omitzero"``: ExternalAzureSecret corresponds to the "external_azure_secret" API field.
- `ExternalAzureURL` (`*string`) — tag ``json:"external_azure_url,omitempty"``: ExternalAzureURL corresponds to the "external_azure_url" API field.
- `ExternalBitbucketClientID` (`*string`) — tag ``json:"external_bitbucket_client_id,omitempty"``: ExternalBitbucketClientID corresponds to the "external_bitbucket_client_id" API field.
- `ExternalBitbucketEmailOptional` (`*bool`) — tag ``json:"external_bitbucket_email_optional,omitempty"``: ExternalBitbucketEmailOptional corresponds to the "external_bitbucket_email_optional" API field.
- `ExternalBitbucketEnabled` (`*bool`) — tag ``json:"external_bitbucket_enabled,omitempty"``: ExternalBitbucketEnabled corresponds to the "external_bitbucket_enabled" API field.
- `ExternalBitbucketSecret` (`Secret`) — tag ``json:"external_bitbucket_secret,omitzero"``: ExternalBitbucketSecret corresponds to the "external_bitbucket_secret" API field.
- `ExternalDiscordClientID` (`*string`) — tag ``json:"external_discord_client_id,omitempty"``: ExternalDiscordClientID corresponds to the "external_discord_client_id" API field.
- `ExternalDiscordEmailOptional` (`*bool`) — tag ``json:"external_discord_email_optional,omitempty"``: ExternalDiscordEmailOptional corresponds to the "external_discord_email_optional" API field.
- `ExternalDiscordEnabled` (`*bool`) — tag ``json:"external_discord_enabled,omitempty"``: ExternalDiscordEnabled corresponds to the "external_discord_enabled" API field.
- `ExternalDiscordSecret` (`Secret`) — tag ``json:"external_discord_secret,omitzero"``: ExternalDiscordSecret corresponds to the "external_discord_secret" API field.
- `ExternalEmailEnabled` (`*bool`) — tag ``json:"external_email_enabled,omitempty"``: ExternalEmailEnabled corresponds to the "external_email_enabled" API field.
- `ExternalEmailMagicLinkDisabled` (`*bool`) — tag ``json:"external_email_magic_link_disabled,omitempty"``: ExternalEmailMagicLinkDisabled corresponds to the "external_email_magic_link_disabled" API field.
- `ExternalFacebookClientID` (`*string`) — tag ``json:"external_facebook_client_id,omitempty"``: ExternalFacebookClientID corresponds to the "external_facebook_client_id" API field.
- `ExternalFacebookEmailOptional` (`*bool`) — tag ``json:"external_facebook_email_optional,omitempty"``: ExternalFacebookEmailOptional corresponds to the "external_facebook_email_optional" API field.
- `ExternalFacebookEnabled` (`*bool`) — tag ``json:"external_facebook_enabled,omitempty"``: ExternalFacebookEnabled corresponds to the "external_facebook_enabled" API field.
- `ExternalFacebookSecret` (`Secret`) — tag ``json:"external_facebook_secret,omitzero"``: ExternalFacebookSecret corresponds to the "external_facebook_secret" API field.
- `ExternalFigmaClientID` (`*string`) — tag ``json:"external_figma_client_id,omitempty"``: ExternalFigmaClientID corresponds to the "external_figma_client_id" API field.
- `ExternalFigmaEmailOptional` (`*bool`) — tag ``json:"external_figma_email_optional,omitempty"``: ExternalFigmaEmailOptional corresponds to the "external_figma_email_optional" API field.
- `ExternalFigmaEnabled` (`*bool`) — tag ``json:"external_figma_enabled,omitempty"``: ExternalFigmaEnabled corresponds to the "external_figma_enabled" API field.
- `ExternalFigmaSecret` (`Secret`) — tag ``json:"external_figma_secret,omitzero"``: ExternalFigmaSecret corresponds to the "external_figma_secret" API field.
- `ExternalGithubClientID` (`*string`) — tag ``json:"external_github_client_id,omitempty"``: ExternalGithubClientID corresponds to the "external_github_client_id" API field.
- `ExternalGithubEmailOptional` (`*bool`) — tag ``json:"external_github_email_optional,omitempty"``: ExternalGithubEmailOptional corresponds to the "external_github_email_optional" API field.
- `ExternalGithubEnabled` (`*bool`) — tag ``json:"external_github_enabled,omitempty"``: ExternalGithubEnabled corresponds to the "external_github_enabled" API field.
- `ExternalGithubSecret` (`Secret`) — tag ``json:"external_github_secret,omitzero"``: ExternalGithubSecret corresponds to the "external_github_secret" API field.
- `ExternalGitlabClientID` (`*string`) — tag ``json:"external_gitlab_client_id,omitempty"``: ExternalGitlabClientID corresponds to the "external_gitlab_client_id" API field.
- `ExternalGitlabEmailOptional` (`*bool`) — tag ``json:"external_gitlab_email_optional,omitempty"``: ExternalGitlabEmailOptional corresponds to the "external_gitlab_email_optional" API field.
- `ExternalGitlabEnabled` (`*bool`) — tag ``json:"external_gitlab_enabled,omitempty"``: ExternalGitlabEnabled corresponds to the "external_gitlab_enabled" API field.
- `ExternalGitlabSecret` (`Secret`) — tag ``json:"external_gitlab_secret,omitzero"``: ExternalGitlabSecret corresponds to the "external_gitlab_secret" API field.
- `ExternalGitlabURL` (`*string`) — tag ``json:"external_gitlab_url,omitempty"``: ExternalGitlabURL corresponds to the "external_gitlab_url" API field.
- `ExternalGoogleAdditionalClientIDS` (`*string`) — tag ``json:"external_google_additional_client_ids,omitempty"``: ExternalGoogleAdditionalClientIDS corresponds to the "external_google_additional_client_ids" API field.
- `ExternalGoogleClientID` (`*string`) — tag ``json:"external_google_client_id,omitempty"``: ExternalGoogleClientID corresponds to the "external_google_client_id" API field.
- `ExternalGoogleEmailOptional` (`*bool`) — tag ``json:"external_google_email_optional,omitempty"``: ExternalGoogleEmailOptional corresponds to the "external_google_email_optional" API field.
- `ExternalGoogleEnabled` (`*bool`) — tag ``json:"external_google_enabled,omitempty"``: ExternalGoogleEnabled corresponds to the "external_google_enabled" API field.
- `ExternalGoogleSecret` (`Secret`) — tag ``json:"external_google_secret,omitzero"``: ExternalGoogleSecret corresponds to the "external_google_secret" API field.
- `ExternalGoogleSkipNonceCheck` (`*bool`) — tag ``json:"external_google_skip_nonce_check,omitempty"``: ExternalGoogleSkipNonceCheck corresponds to the "external_google_skip_nonce_check" API field.
- `ExternalKakaoClientID` (`*string`) — tag ``json:"external_kakao_client_id,omitempty"``: ExternalKakaoClientID corresponds to the "external_kakao_client_id" API field.
- `ExternalKakaoEmailOptional` (`*bool`) — tag ``json:"external_kakao_email_optional,omitempty"``: ExternalKakaoEmailOptional corresponds to the "external_kakao_email_optional" API field.
- `ExternalKakaoEnabled` (`*bool`) — tag ``json:"external_kakao_enabled,omitempty"``: ExternalKakaoEnabled corresponds to the "external_kakao_enabled" API field.
- `ExternalKakaoSecret` (`Secret`) — tag ``json:"external_kakao_secret,omitzero"``: ExternalKakaoSecret corresponds to the "external_kakao_secret" API field.
- `ExternalKeycloakClientID` (`*string`) — tag ``json:"external_keycloak_client_id,omitempty"``: ExternalKeycloakClientID corresponds to the "external_keycloak_client_id" API field.
- `ExternalKeycloakEmailOptional` (`*bool`) — tag ``json:"external_keycloak_email_optional,omitempty"``: ExternalKeycloakEmailOptional corresponds to the "external_keycloak_email_optional" API field.
- `ExternalKeycloakEnabled` (`*bool`) — tag ``json:"external_keycloak_enabled,omitempty"``: ExternalKeycloakEnabled corresponds to the "external_keycloak_enabled" API field.
- `ExternalKeycloakSecret` (`Secret`) — tag ``json:"external_keycloak_secret,omitzero"``: ExternalKeycloakSecret corresponds to the "external_keycloak_secret" API field.
- `ExternalKeycloakURL` (`*string`) — tag ``json:"external_keycloak_url,omitempty"``: ExternalKeycloakURL corresponds to the "external_keycloak_url" API field.
- `ExternalLinkedinOIDCClientID` (`*string`) — tag ``json:"external_linkedin_oidc_client_id,omitempty"``: ExternalLinkedinOIDCClientID corresponds to the "external_linkedin_oidc_client_id" API field.
- `ExternalLinkedinOIDCEmailOptional` (`*bool`) — tag ``json:"external_linkedin_oidc_email_optional,omitempty"``: ExternalLinkedinOIDCEmailOptional corresponds to the "external_linkedin_oidc_email_optional" API field.
- `ExternalLinkedinOIDCEnabled` (`*bool`) — tag ``json:"external_linkedin_oidc_enabled,omitempty"``: ExternalLinkedinOIDCEnabled corresponds to the "external_linkedin_oidc_enabled" API field.
- `ExternalLinkedinOIDCSecret` (`Secret`) — tag ``json:"external_linkedin_oidc_secret,omitzero"``: ExternalLinkedinOIDCSecret corresponds to the "external_linkedin_oidc_secret" API field.
- `ExternalNotionClientID` (`*string`) — tag ``json:"external_notion_client_id,omitempty"``: ExternalNotionClientID corresponds to the "external_notion_client_id" API field.
- `ExternalNotionEmailOptional` (`*bool`) — tag ``json:"external_notion_email_optional,omitempty"``: ExternalNotionEmailOptional corresponds to the "external_notion_email_optional" API field.
- `ExternalNotionEnabled` (`*bool`) — tag ``json:"external_notion_enabled,omitempty"``: ExternalNotionEnabled corresponds to the "external_notion_enabled" API field.
- `ExternalNotionSecret` (`Secret`) — tag ``json:"external_notion_secret,omitzero"``: ExternalNotionSecret corresponds to the "external_notion_secret" API field.
- `ExternalPhoneEnabled` (`*bool`) — tag ``json:"external_phone_enabled,omitempty"``: ExternalPhoneEnabled corresponds to the "external_phone_enabled" API field.
- `ExternalSlackClientID` (`*string`) — tag ``json:"external_slack_client_id,omitempty"``: ExternalSlackClientID corresponds to the "external_slack_client_id" API field.
- `ExternalSlackEmailOptional` (`*bool`) — tag ``json:"external_slack_email_optional,omitempty"``: ExternalSlackEmailOptional corresponds to the "external_slack_email_optional" API field.
- `ExternalSlackEnabled` (`*bool`) — tag ``json:"external_slack_enabled,omitempty"``: ExternalSlackEnabled corresponds to the "external_slack_enabled" API field.
- `ExternalSlackOIDCClientID` (`*string`) — tag ``json:"external_slack_oidc_client_id,omitempty"``: ExternalSlackOIDCClientID corresponds to the "external_slack_oidc_client_id" API field.
- `ExternalSlackOIDCEmailOptional` (`*bool`) — tag ``json:"external_slack_oidc_email_optional,omitempty"``: ExternalSlackOIDCEmailOptional corresponds to the "external_slack_oidc_email_optional" API field.
- `ExternalSlackOIDCEnabled` (`*bool`) — tag ``json:"external_slack_oidc_enabled,omitempty"``: ExternalSlackOIDCEnabled corresponds to the "external_slack_oidc_enabled" API field.
- `ExternalSlackOIDCSecret` (`Secret`) — tag ``json:"external_slack_oidc_secret,omitzero"``: ExternalSlackOIDCSecret corresponds to the "external_slack_oidc_secret" API field.
- `ExternalSlackSecret` (`Secret`) — tag ``json:"external_slack_secret,omitzero"``: ExternalSlackSecret corresponds to the "external_slack_secret" API field.
- `ExternalSpotifyClientID` (`*string`) — tag ``json:"external_spotify_client_id,omitempty"``: ExternalSpotifyClientID corresponds to the "external_spotify_client_id" API field.
- `ExternalSpotifyEmailOptional` (`*bool`) — tag ``json:"external_spotify_email_optional,omitempty"``: ExternalSpotifyEmailOptional corresponds to the "external_spotify_email_optional" API field.
- `ExternalSpotifyEnabled` (`*bool`) — tag ``json:"external_spotify_enabled,omitempty"``: ExternalSpotifyEnabled corresponds to the "external_spotify_enabled" API field.
- `ExternalSpotifySecret` (`Secret`) — tag ``json:"external_spotify_secret,omitzero"``: ExternalSpotifySecret corresponds to the "external_spotify_secret" API field.
- `ExternalTwitchClientID` (`*string`) — tag ``json:"external_twitch_client_id,omitempty"``: ExternalTwitchClientID corresponds to the "external_twitch_client_id" API field.
- `ExternalTwitchEmailOptional` (`*bool`) — tag ``json:"external_twitch_email_optional,omitempty"``: ExternalTwitchEmailOptional corresponds to the "external_twitch_email_optional" API field.
- `ExternalTwitchEnabled` (`*bool`) — tag ``json:"external_twitch_enabled,omitempty"``: ExternalTwitchEnabled corresponds to the "external_twitch_enabled" API field.
- `ExternalTwitchSecret` (`Secret`) — tag ``json:"external_twitch_secret,omitzero"``: ExternalTwitchSecret corresponds to the "external_twitch_secret" API field.
- `ExternalTwitterClientID` (`*string`) — tag ``json:"external_twitter_client_id,omitempty"``: ExternalTwitterClientID corresponds to the "external_twitter_client_id" API field.
- `ExternalTwitterEmailOptional` (`*bool`) — tag ``json:"external_twitter_email_optional,omitempty"``: ExternalTwitterEmailOptional corresponds to the "external_twitter_email_optional" API field.
- `ExternalTwitterEnabled` (`*bool`) — tag ``json:"external_twitter_enabled,omitempty"``: ExternalTwitterEnabled corresponds to the "external_twitter_enabled" API field.
- `ExternalTwitterSecret` (`Secret`) — tag ``json:"external_twitter_secret,omitzero"``: ExternalTwitterSecret corresponds to the "external_twitter_secret" API field.
- `ExternalWeb3EthereumEnabled` (`*bool`) — tag ``json:"external_web3_ethereum_enabled,omitempty"``: ExternalWeb3EthereumEnabled corresponds to the "external_web3_ethereum_enabled" API field.
- `ExternalWeb3SolanaEnabled` (`*bool`) — tag ``json:"external_web3_solana_enabled,omitempty"``: ExternalWeb3SolanaEnabled corresponds to the "external_web3_solana_enabled" API field.
- `ExternalWorkosClientID` (`*string`) — tag ``json:"external_workos_client_id,omitempty"``: ExternalWorkosClientID corresponds to the "external_workos_client_id" API field.
- `ExternalWorkosEnabled` (`*bool`) — tag ``json:"external_workos_enabled,omitempty"``: ExternalWorkosEnabled corresponds to the "external_workos_enabled" API field.
- `ExternalWorkosSecret` (`Secret`) — tag ``json:"external_workos_secret,omitzero"``: ExternalWorkosSecret corresponds to the "external_workos_secret" API field.
- `ExternalWorkosURL` (`*string`) — tag ``json:"external_workos_url,omitempty"``: ExternalWorkosURL corresponds to the "external_workos_url" API field.
- `ExternalXClientID` (`*string`) — tag ``json:"external_x_client_id,omitempty"``: ExternalXClientID corresponds to the "external_x_client_id" API field.
- `ExternalXEmailOptional` (`*bool`) — tag ``json:"external_x_email_optional,omitempty"``: ExternalXEmailOptional corresponds to the "external_x_email_optional" API field.
- `ExternalXEnabled` (`*bool`) — tag ``json:"external_x_enabled,omitempty"``: ExternalXEnabled corresponds to the "external_x_enabled" API field.
- `ExternalXSecret` (`Secret`) — tag ``json:"external_x_secret,omitzero"``: ExternalXSecret corresponds to the "external_x_secret" API field.
- `ExternalZoomClientID` (`*string`) — tag ``json:"external_zoom_client_id,omitempty"``: ExternalZoomClientID corresponds to the "external_zoom_client_id" API field.
- `ExternalZoomEmailOptional` (`*bool`) — tag ``json:"external_zoom_email_optional,omitempty"``: ExternalZoomEmailOptional corresponds to the "external_zoom_email_optional" API field.
- `ExternalZoomEnabled` (`*bool`) — tag ``json:"external_zoom_enabled,omitempty"``: ExternalZoomEnabled corresponds to the "external_zoom_enabled" API field.
- `ExternalZoomSecret` (`Secret`) — tag ``json:"external_zoom_secret,omitzero"``: ExternalZoomSecret corresponds to the "external_zoom_secret" API field.
- `HookAfterUserCreatedEnabled` (`*bool`) — tag ``json:"hook_after_user_created_enabled,omitempty"``: HookAfterUserCreatedEnabled corresponds to the "hook_after_user_created_enabled" API field.
- `HookAfterUserCreatedSecrets` (`Secret`) — tag ``json:"hook_after_user_created_secrets,omitzero"``: HookAfterUserCreatedSecrets corresponds to the "hook_after_user_created_secrets" API field.
- `HookAfterUserCreatedURI` (`*string`) — tag ``json:"hook_after_user_created_uri,omitempty"``: HookAfterUserCreatedURI corresponds to the "hook_after_user_created_uri" API field.
- `HookBeforeUserCreatedEnabled` (`*bool`) — tag ``json:"hook_before_user_created_enabled,omitempty"``: HookBeforeUserCreatedEnabled corresponds to the "hook_before_user_created_enabled" API field.
- `HookBeforeUserCreatedSecrets` (`Secret`) — tag ``json:"hook_before_user_created_secrets,omitzero"``: HookBeforeUserCreatedSecrets corresponds to the "hook_before_user_created_secrets" API field.
- `HookBeforeUserCreatedURI` (`*string`) — tag ``json:"hook_before_user_created_uri,omitempty"``: HookBeforeUserCreatedURI corresponds to the "hook_before_user_created_uri" API field.
- `HookCustomAccessTokenEnabled` (`*bool`) — tag ``json:"hook_custom_access_token_enabled,omitempty"``: HookCustomAccessTokenEnabled corresponds to the "hook_custom_access_token_enabled" API field.
- `HookCustomAccessTokenSecrets` (`Secret`) — tag ``json:"hook_custom_access_token_secrets,omitzero"``: HookCustomAccessTokenSecrets corresponds to the "hook_custom_access_token_secrets" API field.
- `HookCustomAccessTokenURI` (`*string`) — tag ``json:"hook_custom_access_token_uri,omitempty"``: HookCustomAccessTokenURI corresponds to the "hook_custom_access_token_uri" API field.
- `HookMFAVerificationAttemptEnabled` (`*bool`) — tag ``json:"hook_mfa_verification_attempt_enabled,omitempty"``: HookMFAVerificationAttemptEnabled corresponds to the "hook_mfa_verification_attempt_enabled" API field.
- `HookMFAVerificationAttemptSecrets` (`Secret`) — tag ``json:"hook_mfa_verification_attempt_secrets,omitzero"``: HookMFAVerificationAttemptSecrets corresponds to the "hook_mfa_verification_attempt_secrets" API field.
- `HookMFAVerificationAttemptURI` (`*string`) — tag ``json:"hook_mfa_verification_attempt_uri,omitempty"``: HookMFAVerificationAttemptURI corresponds to the "hook_mfa_verification_attempt_uri" API field.
- `HookPasswordVerificationAttemptEnabled` (`*bool`) — tag ``json:"hook_password_verification_attempt_enabled,omitempty"``: HookPasswordVerificationAttemptEnabled corresponds to the "hook_password_verification_attempt_enabled" API field.
- `HookPasswordVerificationAttemptSecrets` (`Secret`) — tag ``json:"hook_password_verification_attempt_secrets,omitzero"``: HookPasswordVerificationAttemptSecrets corresponds to the "hook_password_verification_attempt_secrets" API field.
- `HookPasswordVerificationAttemptURI` (`*string`) — tag ``json:"hook_password_verification_attempt_uri,omitempty"``: HookPasswordVerificationAttemptURI corresponds to the "hook_password_verification_attempt_uri" API field.
- `HookSendEmailEnabled` (`*bool`) — tag ``json:"hook_send_email_enabled,omitempty"``: HookSendEmailEnabled corresponds to the "hook_send_email_enabled" API field.
- `HookSendEmailSecrets` (`Secret`) — tag ``json:"hook_send_email_secrets,omitzero"``: HookSendEmailSecrets corresponds to the "hook_send_email_secrets" API field.
- `HookSendEmailURI` (`*string`) — tag ``json:"hook_send_email_uri,omitempty"``: HookSendEmailURI corresponds to the "hook_send_email_uri" API field.
- `HookSendSMSEnabled` (`*bool`) — tag ``json:"hook_send_sms_enabled,omitempty"``: HookSendSMSEnabled corresponds to the "hook_send_sms_enabled" API field.
- `HookSendSMSSecrets` (`Secret`) — tag ``json:"hook_send_sms_secrets,omitzero"``: HookSendSMSSecrets corresponds to the "hook_send_sms_secrets" API field.
- `HookSendSMSURI` (`*string`) — tag ``json:"hook_send_sms_uri,omitempty"``: HookSendSMSURI corresponds to the "hook_send_sms_uri" API field.
- `JWTExp` (`*int64`) — tag ``json:"jwt_exp,omitempty"``: JWTExp corresponds to the "jwt_exp" API field.
- `MailerAllowUnverifiedEmailSignIns` (`*bool`) — tag ``json:"mailer_allow_unverified_email_sign_ins,omitempty"``: MailerAllowUnverifiedEmailSignIns corresponds to the "mailer_allow_unverified_email_sign_ins" API field.
- `MailerAutoconfirm` (`*bool`) — tag ``json:"mailer_autoconfirm,omitempty"``: MailerAutoconfirm corresponds to the "mailer_autoconfirm" API field.
- `MailerNotificationsEmailChangedEnabled` (`*bool`) — tag ``json:"mailer_notifications_email_changed_enabled,omitempty"``: MailerNotificationsEmailChangedEnabled corresponds to the "mailer_notifications_email_changed_enabled" API field.
- `MailerNotificationsIdentityLinkedEnabled` (`*bool`) — tag ``json:"mailer_notifications_identity_linked_enabled,omitempty"``: MailerNotificationsIdentityLinkedEnabled corresponds to the "mailer_notifications_identity_linked_enabled" API field.
- `MailerNotificationsIdentityUnlinkedEnabled` (`*bool`) — tag ``json:"mailer_notifications_identity_unlinked_enabled,omitempty"``: MailerNotificationsIdentityUnlinkedEnabled corresponds to the "mailer_notifications_identity_unlinked_enabled" API field.
- `MailerNotificationsMFAFactorEnrolledEnabled` (`*bool`) — tag ``json:"mailer_notifications_mfa_factor_enrolled_enabled,omitempty"``: MailerNotificationsMFAFactorEnrolledEnabled corresponds to the "mailer_notifications_mfa_factor_enrolled_enabled" API field.
- `MailerNotificationsMFAFactorUnenrolledEnabled` (`*bool`) — tag ``json:"mailer_notifications_mfa_factor_unenrolled_enabled,omitempty"``: MailerNotificationsMFAFactorUnenrolledEnabled corresponds to the "mailer_notifications_mfa_factor_unenrolled_enabled" API field.
- `MailerNotificationsPasswordChangedEnabled` (`*bool`) — tag ``json:"mailer_notifications_password_changed_enabled,omitempty"``: MailerNotificationsPasswordChangedEnabled corresponds to the "mailer_notifications_password_changed_enabled" API field.
- `MailerNotificationsPhoneChangedEnabled` (`*bool`) — tag ``json:"mailer_notifications_phone_changed_enabled,omitempty"``: MailerNotificationsPhoneChangedEnabled corresponds to the "mailer_notifications_phone_changed_enabled" API field.
- `MailerOTPExp` (`*int64`) — tag ``json:"mailer_otp_exp,omitempty"``: MailerOTPExp corresponds to the "mailer_otp_exp" API field.
- `MailerOTPLength` (`*int64`) — tag ``json:"mailer_otp_length,omitempty"``: MailerOTPLength corresponds to the "mailer_otp_length" API field.
- `MailerSecureEmailChangeEnabled` (`*bool`) — tag ``json:"mailer_secure_email_change_enabled,omitempty"``: MailerSecureEmailChangeEnabled corresponds to the "mailer_secure_email_change_enabled" API field.
- `MailerSubjectsConfirmation` (`*string`) — tag ``json:"mailer_subjects_confirmation,omitempty"``: MailerSubjectsConfirmation corresponds to the "mailer_subjects_confirmation" API field.
- `MailerSubjectsEmailChange` (`*string`) — tag ``json:"mailer_subjects_email_change,omitempty"``: MailerSubjectsEmailChange corresponds to the "mailer_subjects_email_change" API field.
- `MailerSubjectsEmailChangedNotification` (`*string`) — tag ``json:"mailer_subjects_email_changed_notification,omitempty"``: MailerSubjectsEmailChangedNotification corresponds to the "mailer_subjects_email_changed_notification" API field.
- `MailerSubjectsIdentityLinkedNotification` (`*string`) — tag ``json:"mailer_subjects_identity_linked_notification,omitempty"``: MailerSubjectsIdentityLinkedNotification corresponds to the "mailer_subjects_identity_linked_notification" API field.
- `MailerSubjectsIdentityUnlinkedNotification` (`*string`) — tag ``json:"mailer_subjects_identity_unlinked_notification,omitempty"``: MailerSubjectsIdentityUnlinkedNotification corresponds to the "mailer_subjects_identity_unlinked_notification" API field.
- `MailerSubjectsInvite` (`*string`) — tag ``json:"mailer_subjects_invite,omitempty"``: MailerSubjectsInvite corresponds to the "mailer_subjects_invite" API field.
- `MailerSubjectsMagicLink` (`*string`) — tag ``json:"mailer_subjects_magic_link,omitempty"``: MailerSubjectsMagicLink corresponds to the "mailer_subjects_magic_link" API field.
- `MailerSubjectsMFAFactorEnrolledNotification` (`*string`) — tag ``json:"mailer_subjects_mfa_factor_enrolled_notification,omitempty"``: MailerSubjectsMFAFactorEnrolledNotification corresponds to the "mailer_subjects_mfa_factor_enrolled_notification" API field.
- `MailerSubjectsMFAFactorUnenrolledNotification` (`*string`) — tag ``json:"mailer_subjects_mfa_factor_unenrolled_notification,omitempty"``: MailerSubjectsMFAFactorUnenrolledNotification corresponds to the "mailer_subjects_mfa_factor_unenrolled_notification" API field.
- `MailerSubjectsPasswordChangedNotification` (`*string`) — tag ``json:"mailer_subjects_password_changed_notification,omitempty"``: MailerSubjectsPasswordChangedNotification corresponds to the "mailer_subjects_password_changed_notification" API field.
- `MailerSubjectsPhoneChangedNotification` (`*string`) — tag ``json:"mailer_subjects_phone_changed_notification,omitempty"``: MailerSubjectsPhoneChangedNotification corresponds to the "mailer_subjects_phone_changed_notification" API field.
- `MailerSubjectsReauthentication` (`*string`) — tag ``json:"mailer_subjects_reauthentication,omitempty"``: MailerSubjectsReauthentication corresponds to the "mailer_subjects_reauthentication" API field.
- `MailerSubjectsRecovery` (`*string`) — tag ``json:"mailer_subjects_recovery,omitempty"``: MailerSubjectsRecovery corresponds to the "mailer_subjects_recovery" API field.
- `MailerTemplatesConfirmationContent` (`*string`) — tag ``json:"mailer_templates_confirmation_content,omitempty"``: MailerTemplatesConfirmationContent corresponds to the "mailer_templates_confirmation_content" API field.
- `MailerTemplatesEmailChangeContent` (`*string`) — tag ``json:"mailer_templates_email_change_content,omitempty"``: MailerTemplatesEmailChangeContent corresponds to the "mailer_templates_email_change_content" API field.
- `MailerTemplatesEmailChangedNotificationContent` (`*string`) — tag ``json:"mailer_templates_email_changed_notification_content,omitempty"``: MailerTemplatesEmailChangedNotificationContent corresponds to the "mailer_templates_email_changed_notification_content" API field.
- `MailerTemplatesIdentityLinkedNotificationContent` (`*string`) — tag ``json:"mailer_templates_identity_linked_notification_content,omitempty"``: MailerTemplatesIdentityLinkedNotificationContent corresponds to the "mailer_templates_identity_linked_notification_content" API field.
- `MailerTemplatesIdentityUnlinkedNotificationContent` (`*string`) — tag ``json:"mailer_templates_identity_unlinked_notification_content,omitempty"``: MailerTemplatesIdentityUnlinkedNotificationContent corresponds to the "mailer_templates_identity_unlinked_notification_content" API field.
- `MailerTemplatesInviteContent` (`*string`) — tag ``json:"mailer_templates_invite_content,omitempty"``: MailerTemplatesInviteContent corresponds to the "mailer_templates_invite_content" API field.
- `MailerTemplatesMagicLinkContent` (`*string`) — tag ``json:"mailer_templates_magic_link_content,omitempty"``: MailerTemplatesMagicLinkContent corresponds to the "mailer_templates_magic_link_content" API field.
- `MailerTemplatesMFAFactorEnrolledNotificationContent` (`*string`) — tag ``json:"mailer_templates_mfa_factor_enrolled_notification_content,omitempty"``: MailerTemplatesMFAFactorEnrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_enrolled_notification_content" API field.
- `MailerTemplatesMFAFactorUnenrolledNotificationContent` (`*string`) — tag ``json:"mailer_templates_mfa_factor_unenrolled_notification_content,omitempty"``: MailerTemplatesMFAFactorUnenrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_unenrolled_notification_content" API field.
- `MailerTemplatesPasswordChangedNotificationContent` (`*string`) — tag ``json:"mailer_templates_password_changed_notification_content,omitempty"``: MailerTemplatesPasswordChangedNotificationContent corresponds to the "mailer_templates_password_changed_notification_content" API field.
- `MailerTemplatesPhoneChangedNotificationContent` (`*string`) — tag ``json:"mailer_templates_phone_changed_notification_content,omitempty"``: MailerTemplatesPhoneChangedNotificationContent corresponds to the "mailer_templates_phone_changed_notification_content" API field.
- `MailerTemplatesReauthenticationContent` (`*string`) — tag ``json:"mailer_templates_reauthentication_content,omitempty"``: MailerTemplatesReauthenticationContent corresponds to the "mailer_templates_reauthentication_content" API field.
- `MailerTemplatesRecoveryContent` (`*string`) — tag ``json:"mailer_templates_recovery_content,omitempty"``: MailerTemplatesRecoveryContent corresponds to the "mailer_templates_recovery_content" API field.
- `MFAMaxEnrolledFactors` (`*int64`) — tag ``json:"mfa_max_enrolled_factors,omitempty"``: MFAMaxEnrolledFactors corresponds to the "mfa_max_enrolled_factors" API field.
- `MFAPhoneEnrollEnabled` (`*bool`) — tag ``json:"mfa_phone_enroll_enabled,omitempty"``: MFAPhoneEnrollEnabled corresponds to the "mfa_phone_enroll_enabled" API field.
- `MFAPhoneMaxFrequency` (`*int64`) — tag ``json:"mfa_phone_max_frequency,omitempty"``: MFAPhoneMaxFrequency corresponds to the "mfa_phone_max_frequency" API field.
- `MFAPhoneOTPLength` (`*int64`) — tag ``json:"mfa_phone_otp_length,omitempty"``: MFAPhoneOTPLength corresponds to the "mfa_phone_otp_length" API field.
- `MFAPhoneTemplate` (`*string`) — tag ``json:"mfa_phone_template,omitempty"``: MFAPhoneTemplate corresponds to the "mfa_phone_template" API field.
- `MFAPhoneVerifyEnabled` (`*bool`) — tag ``json:"mfa_phone_verify_enabled,omitempty"``: MFAPhoneVerifyEnabled corresponds to the "mfa_phone_verify_enabled" API field.
- `MFATOTPEnrollEnabled` (`*bool`) — tag ``json:"mfa_totp_enroll_enabled,omitempty"``: MFATOTPEnrollEnabled corresponds to the "mfa_totp_enroll_enabled" API field.
- `MFATOTPVerifyEnabled` (`*bool`) — tag ``json:"mfa_totp_verify_enabled,omitempty"``: MFATOTPVerifyEnabled corresponds to the "mfa_totp_verify_enabled" API field.
- `MFAWebAuthnEnrollEnabled` (`*bool`) — tag ``json:"mfa_web_authn_enroll_enabled,omitempty"``: MFAWebAuthnEnrollEnabled corresponds to the "mfa_web_authn_enroll_enabled" API field.
- `MFAWebAuthnVerifyEnabled` (`*bool`) — tag ``json:"mfa_web_authn_verify_enabled,omitempty"``: MFAWebAuthnVerifyEnabled corresponds to the "mfa_web_authn_verify_enabled" API field.
- `NimbusOAUTHClientID` (`*string`) — tag ``json:"nimbus_oauth_client_id,omitempty"``: NimbusOAUTHClientID corresponds to the "nimbus_oauth_client_id" API field.
- `NimbusOAUTHClientSecret` (`Secret`) — tag ``json:"nimbus_oauth_client_secret,omitzero"``: NimbusOAUTHClientSecret corresponds to the "nimbus_oauth_client_secret" API field.
- `OAUTHServerAllowDynamicRegistration` (`*bool`) — tag ``json:"oauth_server_allow_dynamic_registration,omitempty"``: OAUTHServerAllowDynamicRegistration corresponds to the "oauth_server_allow_dynamic_registration" API field.
- `OAUTHServerAuthorizationPath` (`*string`) — tag ``json:"oauth_server_authorization_path,omitempty"``: OAUTHServerAuthorizationPath corresponds to the "oauth_server_authorization_path" API field.
- `OAUTHServerEnabled` (`*bool`) — tag ``json:"oauth_server_enabled,omitempty"``: OAUTHServerEnabled corresponds to the "oauth_server_enabled" API field.
- `PasskeyEnabled` (`*bool`) — tag ``json:"passkey_enabled,omitempty"``: PasskeyEnabled corresponds to the "passkey_enabled" API field.
- `PasswordHibpEnabled` (`*bool`) — tag ``json:"password_hibp_enabled,omitempty"``: PasswordHibpEnabled corresponds to the "password_hibp_enabled" API field.
- `PasswordMinLength` (`*int64`) — tag ``json:"password_min_length,omitempty"``: PasswordMinLength corresponds to the "password_min_length" API field.
- `PasswordRequiredCharacters` (`*string`) — tag ``json:"password_required_characters,omitempty"``: PasswordRequiredCharacters corresponds to the "password_required_characters" API field.
- `RateLimitAnonymousUsers` (`*int64`) — tag ``json:"rate_limit_anonymous_users,omitempty"``: RateLimitAnonymousUsers corresponds to the "rate_limit_anonymous_users" API field.
- `RateLimitEmailSent` (`*int64`) — tag ``json:"rate_limit_email_sent,omitempty"``: RateLimitEmailSent corresponds to the "rate_limit_email_sent" API field.
- `RateLimitOTP` (`*int64`) — tag ``json:"rate_limit_otp,omitempty"``: RateLimitOTP corresponds to the "rate_limit_otp" API field.
- `RateLimitSMSSent` (`*int64`) — tag ``json:"rate_limit_sms_sent,omitempty"``: RateLimitSMSSent corresponds to the "rate_limit_sms_sent" API field.
- `RateLimitTokenRefresh` (`*int64`) — tag ``json:"rate_limit_token_refresh,omitempty"``: RateLimitTokenRefresh corresponds to the "rate_limit_token_refresh" API field.
- `RateLimitVerify` (`*int64`) — tag ``json:"rate_limit_verify,omitempty"``: RateLimitVerify corresponds to the "rate_limit_verify" API field.
- `RateLimitWeb3` (`*int64`) — tag ``json:"rate_limit_web3,omitempty"``: RateLimitWeb3 corresponds to the "rate_limit_web3" API field.
- `RefreshTokenRotationEnabled` (`*bool`) — tag ``json:"refresh_token_rotation_enabled,omitempty"``: RefreshTokenRotationEnabled corresponds to the "refresh_token_rotation_enabled" API field.
- `SAMLEnabled` (`*bool`) — tag ``json:"saml_enabled,omitempty"``: SAMLEnabled corresponds to the "saml_enabled" API field.
- `SAMLExternalURL` (`*string`) — tag ``json:"saml_external_url,omitempty"``: SAMLExternalURL corresponds to the "saml_external_url" API field.
- `SecurityCaptchaEnabled` (`*bool`) — tag ``json:"security_captcha_enabled,omitempty"``: SecurityCaptchaEnabled corresponds to the "security_captcha_enabled" API field.
- `SecurityCaptchaProvider` (`*string`) — tag ``json:"security_captcha_provider,omitempty"``: SecurityCaptchaProvider corresponds to the "security_captcha_provider" API field.
- `SecurityCaptchaSecret` (`Secret`) — tag ``json:"security_captcha_secret,omitzero"``: SecurityCaptchaSecret corresponds to the "security_captcha_secret" API field.
- `SecurityManualLinkingEnabled` (`*bool`) — tag ``json:"security_manual_linking_enabled,omitempty"``: SecurityManualLinkingEnabled corresponds to the "security_manual_linking_enabled" API field.
- `SecurityRefreshTokenReuseInterval` (`*int64`) — tag ``json:"security_refresh_token_reuse_interval,omitempty"``: SecurityRefreshTokenReuseInterval is refresh token reuse interval in seconds. Maximum 300 seconds (5 minutes).
- `SecuritySbForwardedForEnabled` (`*bool`) — tag ``json:"security_sb_forwarded_for_enabled,omitempty"``: SecuritySbForwardedForEnabled corresponds to the "security_sb_forwarded_for_enabled" API field.
- `SecurityUpdatePasswordRequireCurrentPassword` (`*bool`) — tag ``json:"security_update_password_require_current_password,omitempty"``: SecurityUpdatePasswordRequireCurrentPassword is require the user's current password when updating their password.
- `SecurityUpdatePasswordRequireReauthentication` (`*bool`) — tag ``json:"security_update_password_require_reauthentication,omitempty"``: SecurityUpdatePasswordRequireReauthentication corresponds to the "security_update_password_require_reauthentication" API field.
- `SessionsInactivityTimeout` (`*float64`) — tag ``json:"sessions_inactivity_timeout,omitempty"``: SessionsInactivityTimeout is session inactivity timeout in hours. Maximum 8760 hours (1 year).
- `SessionsSinglePerUser` (`*bool`) — tag ``json:"sessions_single_per_user,omitempty"``: SessionsSinglePerUser corresponds to the "sessions_single_per_user" API field.
- `SessionsTags` (`*string`) — tag ``json:"sessions_tags,omitempty"``: SessionsTags corresponds to the "sessions_tags" API field.
- `SessionsTimebox` (`*float64`) — tag ``json:"sessions_timebox,omitempty"``: SessionsTimebox is session timebox in hours. Maximum 8760 hours (1 year).
- `SiteURL` (`*string`) — tag ``json:"site_url,omitempty"``: SiteURL corresponds to the "site_url" API field.
- `SMSAutoconfirm` (`*bool`) — tag ``json:"sms_autoconfirm,omitempty"``: SMSAutoconfirm corresponds to the "sms_autoconfirm" API field.
- `SMSMaxFrequency` (`*int64`) — tag ``json:"sms_max_frequency,omitempty"``: SMSMaxFrequency corresponds to the "sms_max_frequency" API field.
- `SMSMessagebirdAccessKey` (`Secret`) — tag ``json:"sms_messagebird_access_key,omitzero"``: SMSMessagebirdAccessKey corresponds to the "sms_messagebird_access_key" API field.
- `SMSMessagebirdOriginator` (`*string`) — tag ``json:"sms_messagebird_originator,omitempty"``: SMSMessagebirdOriginator corresponds to the "sms_messagebird_originator" API field.
- `SMSOTPExp` (`*int64`) — tag ``json:"sms_otp_exp,omitempty"``: SMSOTPExp corresponds to the "sms_otp_exp" API field.
- `SMSOTPLength` (`*int64`) — tag ``json:"sms_otp_length,omitempty"``: SMSOTPLength corresponds to the "sms_otp_length" API field.
- `SMSProvider` (`*string`) — tag ``json:"sms_provider,omitempty"``: SMSProvider corresponds to the "sms_provider" API field.
- `SMSTemplate` (`*string`) — tag ``json:"sms_template,omitempty"``: SMSTemplate corresponds to the "sms_template" API field.
- `SMSTestOTP` (`*string`) — tag ``json:"sms_test_otp,omitempty"``: SMSTestOTP corresponds to the "sms_test_otp" API field.
- `SMSTestOTPValidUntil` (`*string`) — tag ``json:"sms_test_otp_valid_until,omitempty"``: SMSTestOTPValidUntil corresponds to the "sms_test_otp_valid_until" API field.
- `SMSTextlocalAPIKey` (`Secret`) — tag ``json:"sms_textlocal_api_key,omitzero"``: SMSTextlocalAPIKey corresponds to the "sms_textlocal_api_key" API field.
- `SMSTextlocalSender` (`*string`) — tag ``json:"sms_textlocal_sender,omitempty"``: SMSTextlocalSender corresponds to the "sms_textlocal_sender" API field.
- `SMSTwilioAccountSid` (`*string`) — tag ``json:"sms_twilio_account_sid,omitempty"``: SMSTwilioAccountSid corresponds to the "sms_twilio_account_sid" API field.
- `SMSTwilioAuthToken` (`Secret`) — tag ``json:"sms_twilio_auth_token,omitzero"``: SMSTwilioAuthToken corresponds to the "sms_twilio_auth_token" API field.
- `SMSTwilioContentSid` (`*string`) — tag ``json:"sms_twilio_content_sid,omitempty"``: SMSTwilioContentSid corresponds to the "sms_twilio_content_sid" API field.
- `SMSTwilioMessageServiceSid` (`*string`) — tag ``json:"sms_twilio_message_service_sid,omitempty"``: SMSTwilioMessageServiceSid corresponds to the "sms_twilio_message_service_sid" API field.
- `SMSTwilioVerifyAccountSid` (`*string`) — tag ``json:"sms_twilio_verify_account_sid,omitempty"``: SMSTwilioVerifyAccountSid corresponds to the "sms_twilio_verify_account_sid" API field.
- `SMSTwilioVerifyAuthToken` (`Secret`) — tag ``json:"sms_twilio_verify_auth_token,omitzero"``: SMSTwilioVerifyAuthToken corresponds to the "sms_twilio_verify_auth_token" API field.
- `SMSTwilioVerifyMessageServiceSid` (`*string`) — tag ``json:"sms_twilio_verify_message_service_sid,omitempty"``: SMSTwilioVerifyMessageServiceSid corresponds to the "sms_twilio_verify_message_service_sid" API field.
- `SMSVonageAPIKey` (`Secret`) — tag ``json:"sms_vonage_api_key,omitzero"``: SMSVonageAPIKey corresponds to the "sms_vonage_api_key" API field.
- `SMSVonageAPISecret` (`Secret`) — tag ``json:"sms_vonage_api_secret,omitzero"``: SMSVonageAPISecret corresponds to the "sms_vonage_api_secret" API field.
- `SMSVonageFrom` (`*string`) — tag ``json:"sms_vonage_from,omitempty"``: SMSVonageFrom corresponds to the "sms_vonage_from" API field.
- `SMTPAdminEmail` (`*string`) — tag ``json:"smtp_admin_email,omitempty"``: SMTPAdminEmail corresponds to the "smtp_admin_email" API field.
- `SMTPHost` (`*string`) — tag ``json:"smtp_host,omitempty"``: SMTPHost corresponds to the "smtp_host" API field.
- `SMTPMaxFrequency` (`*int64`) — tag ``json:"smtp_max_frequency,omitempty"``: SMTPMaxFrequency corresponds to the "smtp_max_frequency" API field.
- `SMTPPass` (`Secret`) — tag ``json:"smtp_pass,omitzero"``: SMTPPass corresponds to the "smtp_pass" API field.
- `SMTPPort` (`*string`) — tag ``json:"smtp_port,omitempty"``: SMTPPort corresponds to the "smtp_port" API field.
- `SMTPSenderName` (`*string`) — tag ``json:"smtp_sender_name,omitempty"``: SMTPSenderName corresponds to the "smtp_sender_name" API field.
- `SMTPUser` (`*string`) — tag ``json:"smtp_user,omitempty"``: SMTPUser corresponds to the "smtp_user" API field.
- `URIAllowList` (`*string`) — tag ``json:"uri_allow_list,omitempty"``: URIAllowList corresponds to the "uri_allow_list" API field.
- `WebauthnRpDisplayName` (`*string`) — tag ``json:"webauthn_rp_display_name,omitempty"``: WebauthnRpDisplayName corresponds to the "webauthn_rp_display_name" API field.
- `WebauthnRpID` (`*string`) — tag ``json:"webauthn_rp_id,omitempty"``: WebauthnRpID corresponds to the "webauthn_rp_id" API field.
- `WebauthnRpOrigins` (`*string`) — tag ``json:"webauthn_rp_origins,omitempty"``: WebauthnRpOrigins corresponds to the "webauthn_rp_origins" API field.

#### `type UpdateBackupScheduleBody` (struct)

```go
type UpdateBackupScheduleBody struct {
	// ScheduleFor is time of day to schedule daily backups, in UTC. Format: HH:MM:SS.
	ScheduleFor string `json:"schedule_for"`
}
```

UpdateBackupScheduleBody represents the V1UpdateBackupScheduleBody payload in the Supabase Management API.

**Campos:**

- `ScheduleFor` (`string`) — tag ``json:"schedule_for"``: ScheduleFor is time of day to schedule daily backups, in UTC. Format: HH:MM:SS.

#### `type UpdateBranchBody` (struct)

```go
type UpdateBranchBody struct {
	// BranchName corresponds to the "branch_name" API field.
	BranchName *string `json:"branch_name,omitempty"`
	// GitBranch corresponds to the "git_branch" API field.
	GitBranch *string `json:"git_branch,omitempty"`
	// NotifyURL is hTTP endpoint to receive branch status updates.
	NotifyURL *string `json:"notify_url,omitempty"`
	// Persistent corresponds to the "persistent" API field.
	Persistent *bool `json:"persistent,omitempty"`
	// RequestReview corresponds to the "request_review" API field.
	RequestReview *bool `json:"request_review,omitempty"`
	// ResetOnPush is this field is deprecated and will be ignored. Use v1-reset-a-branch endpoint directly instead.
	ResetOnPush *bool `json:"reset_on_push,omitempty"`
	// Status corresponds to the "status" API field.
	Status *string `json:"status,omitempty"`
}
```

UpdateBranchBody represents the UpdateBranchBody payload in the Supabase Management API.

**Campos:**

- `BranchName` (`*string`) — tag ``json:"branch_name,omitempty"``: BranchName corresponds to the "branch_name" API field.
- `GitBranch` (`*string`) — tag ``json:"git_branch,omitempty"``: GitBranch corresponds to the "git_branch" API field.
- `NotifyURL` (`*string`) — tag ``json:"notify_url,omitempty"``: NotifyURL is hTTP endpoint to receive branch status updates.
- `Persistent` (`*bool`) — tag ``json:"persistent,omitempty"``: Persistent corresponds to the "persistent" API field.
- `RequestReview` (`*bool`) — tag ``json:"request_review,omitempty"``: RequestReview corresponds to the "request_review" API field.
- `ResetOnPush` (`*bool`) — tag ``json:"reset_on_push,omitempty"``: ResetOnPush is this field is deprecated and will be ignored. Use v1-reset-a-branch endpoint directly instead.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status corresponds to the "status" API field.

#### `type UpdateCustomHostnameBody` (struct)

```go
type UpdateCustomHostnameBody struct {
	// CustomHostname corresponds to the "custom_hostname" API field.
	CustomHostname string `json:"custom_hostname"`
}
```

UpdateCustomHostnameBody represents the UpdateCustomHostnameBody payload in the Supabase Management API.

**Campos:**

- `CustomHostname` (`string`) — tag ``json:"custom_hostname"``: CustomHostname corresponds to the "custom_hostname" API field.

#### `type UpdateCustomHostnameResponse` (struct)

```go
type UpdateCustomHostnameResponse struct {
	// CustomHostname corresponds to the "custom_hostname" API field.
	CustomHostname string `json:"custom_hostname,omitempty"`
	// Data corresponds to the "data" API field.
	Data UpdateCustomHostnameResponseData `json:"data"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UpdateCustomHostnameResponse represents the UpdateCustomHostnameResponse_Output payload in the Supabase Management API.

**Campos:**

- `CustomHostname` (`string`) — tag ``json:"custom_hostname,omitempty"``: CustomHostname corresponds to the "custom_hostname" API field.
- `Data` (`UpdateCustomHostnameResponseData`) — tag ``json:"data"``: Data corresponds to the "data" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x UpdateCustomHostnameResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes UpdateCustomHostnameResponse merged with any unknown fields preserved in Extra.

```go
func (x *UpdateCustomHostnameResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes UpdateCustomHostnameResponse while preserving unknown fields in Extra.

#### `type UpdateCustomHostnameResponseData` (struct)

```go
type UpdateCustomHostnameResponseData struct {
	// Errors corresponds to the "errors" API field.
	Errors []json.RawMessage `json:"errors"`
	// Messages corresponds to the "messages" API field.
	Messages []json.RawMessage `json:"messages"`
	// Result corresponds to the "result" API field.
	Result UpdateCustomHostnameResponseDataResult `json:"result"`
	// Success corresponds to the "success" API field.
	Success bool `json:"success"`
}
```

UpdateCustomHostnameResponseData represents the UpdateCustomHostnameResponse.data payload in the Supabase Management API.

**Campos:**

- `Errors` (`[]json.RawMessage`) — tag ``json:"errors"``: Errors corresponds to the "errors" API field.
- `Messages` (`[]json.RawMessage`) — tag ``json:"messages"``: Messages corresponds to the "messages" API field.
- `Result` (`UpdateCustomHostnameResponseDataResult`) — tag ``json:"result"``: Result corresponds to the "result" API field.
- `Success` (`bool`) — tag ``json:"success"``: Success corresponds to the "success" API field.

#### `type UpdateCustomHostnameResponseDataResult` (struct)

```go
type UpdateCustomHostnameResponseDataResult struct {
	// CustomOriginServer corresponds to the "custom_origin_server" API field.
	CustomOriginServer string `json:"custom_origin_server,omitempty"`
	// Hostname corresponds to the "hostname" API field.
	Hostname string `json:"hostname"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// OwnershipVerification corresponds to the "ownership_verification" API field.
	OwnershipVerification *UpdateCustomHostnameResponseDataResultOwnershipVerification `json:"ownership_verification,omitempty"`
	// SSL corresponds to the "ssl" API field.
	SSL *UpdateCustomHostnameResponseDataResultSSL `json:"ssl,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status,omitempty"`
	// VerificationErrors corresponds to the "verification_errors" API field.
	VerificationErrors []string `json:"verification_errors,omitempty"`
}
```

UpdateCustomHostnameResponseDataResult represents the UpdateCustomHostnameResponseData.result payload in the Supabase Management API.

**Campos:**

- `CustomOriginServer` (`string`) — tag ``json:"custom_origin_server,omitempty"``: CustomOriginServer corresponds to the "custom_origin_server" API field.
- `Hostname` (`string`) — tag ``json:"hostname"``: Hostname corresponds to the "hostname" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `OwnershipVerification` (`*UpdateCustomHostnameResponseDataResultOwnershipVerification`) — tag ``json:"ownership_verification,omitempty"``: OwnershipVerification corresponds to the "ownership_verification" API field.
- `SSL` (`*UpdateCustomHostnameResponseDataResultSSL`) — tag ``json:"ssl,omitempty"``: SSL corresponds to the "ssl" API field.
- `Status` (`string`) — tag ``json:"status,omitempty"``: Status corresponds to the "status" API field.
- `VerificationErrors` (`[]string`) — tag ``json:"verification_errors,omitempty"``: VerificationErrors corresponds to the "verification_errors" API field.

#### `type UpdateCustomHostnameResponseDataResultOwnershipVerification` (struct)

```go
type UpdateCustomHostnameResponseDataResultOwnershipVerification struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
	// Value corresponds to the "value" API field.
	Value string `json:"value,omitempty"`
}
```

UpdateCustomHostnameResponseDataResultOwnershipVerification represents the UpdateCustomHostnameResponseDataResult.ownership_verification payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type corresponds to the "type" API field.
- `Value` (`string`) — tag ``json:"value,omitempty"``: Value corresponds to the "value" API field.

#### `type UpdateCustomHostnameResponseDataResultSSL` (struct)

```go
type UpdateCustomHostnameResponseDataResultSSL struct {
	// Status corresponds to the "status" API field.
	Status string `json:"status,omitempty"`
	// ValidationErrors corresponds to the "validation_errors" API field.
	ValidationErrors []UpdateCustomHostnameResponseDataResultSSLValidationErrorsItem `json:"validation_errors,omitempty"`
	// ValidationRecords corresponds to the "validation_records" API field.
	ValidationRecords []UpdateCustomHostnameResponseDataResultSSLValidationRecordsItem `json:"validation_records,omitempty"`
}
```

UpdateCustomHostnameResponseDataResultSSL represents the UpdateCustomHostnameResponseDataResult.ssl payload in the Supabase Management API.

**Campos:**

- `Status` (`string`) — tag ``json:"status,omitempty"``: Status corresponds to the "status" API field.
- `ValidationErrors` (`[]UpdateCustomHostnameResponseDataResultSSLValidationErrorsItem`) — tag ``json:"validation_errors,omitempty"``: ValidationErrors corresponds to the "validation_errors" API field.
- `ValidationRecords` (`[]UpdateCustomHostnameResponseDataResultSSLValidationRecordsItem`) — tag ``json:"validation_records,omitempty"``: ValidationRecords corresponds to the "validation_records" API field.

#### `type UpdateCustomHostnameResponseDataResultSSLValidationErrorsItem` (struct)

```go
type UpdateCustomHostnameResponseDataResultSSLValidationErrorsItem struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
}
```

UpdateCustomHostnameResponseDataResultSSLValidationErrorsItem represents the UpdateCustomHostnameResponseDataResultSSL.validation_errorsItem payload in the Supabase Management API.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.

#### `type UpdateCustomHostnameResponseDataResultSSLValidationRecordsItem` (struct)

```go
type UpdateCustomHostnameResponseDataResultSSLValidationRecordsItem struct {
	// TxtName corresponds to the "txt_name" API field.
	TxtName string `json:"txt_name,omitempty"`
	// TxtValue corresponds to the "txt_value" API field.
	TxtValue string `json:"txt_value,omitempty"`
}
```

UpdateCustomHostnameResponseDataResultSSLValidationRecordsItem represents the UpdateCustomHostnameResponseDataResultSSL.validation_recordsItem payload in the Supabase Management API.

**Campos:**

- `TxtName` (`string`) — tag ``json:"txt_name,omitempty"``: TxtName corresponds to the "txt_name" API field.
- `TxtValue` (`string`) — tag ``json:"txt_value,omitempty"``: TxtValue corresponds to the "txt_value" API field.

#### `type UpdateFunctionBodyJSON` (struct)

```go
type UpdateFunctionBodyJSON struct {
	// Body corresponds to the "body" API field.
	Body *string `json:"body,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT *bool `json:"verify_jwt,omitempty"`
}
```

UpdateFunctionBodyJSON represents the V1UpdateFunctionBodyJson payload in the Supabase Management API.

**Campos:**

- `Body` (`*string`) — tag ``json:"body,omitempty"``: Body corresponds to the "body" API field.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `VerifyJWT` (`*bool`) — tag ``json:"verify_jwt,omitempty"``: VerifyJWT corresponds to the "verify_jwt" API field.

#### `type UpdateJITAccessBody` (struct)

```go
type UpdateJITAccessBody struct {
	// Roles corresponds to the "roles" API field.
	Roles []UpdateJITAccessBodyRolesItem `json:"roles"`
	// UserID corresponds to the "user_id" API field.
	UserID string `json:"user_id"`
}
```

UpdateJITAccessBody represents the UpdateJitAccessBody payload in the Supabase Management API.

**Campos:**

- `Roles` (`[]UpdateJITAccessBodyRolesItem`) — tag ``json:"roles"``: Roles corresponds to the "roles" API field.
- `UserID` (`string`) — tag ``json:"user_id"``: UserID corresponds to the "user_id" API field.

#### `type UpdateJITAccessBodyRolesItem` (struct)

```go
type UpdateJITAccessBodyRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *UpdateJITAccessBodyRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly *bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt *float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}
```

UpdateJITAccessBodyRolesItem represents the UpdateJITAccessBody.rolesItem payload in the Supabase Management API.

**Campos:**

- `AllowedNetworks` (`*UpdateJITAccessBodyRolesItemAllowedNetworks`) — tag ``json:"allowed_networks,omitempty"``: AllowedNetworks corresponds to the "allowed_networks" API field.
- `BranchesOnly` (`*bool`) — tag ``json:"branches_only,omitempty"``: BranchesOnly corresponds to the "branches_only" API field.
- `ExpiresAt` (`*float64`) — tag ``json:"expires_at,omitempty"``: ExpiresAt corresponds to the "expires_at" API field.
- `Role` (`string`) — tag ``json:"role"``: Role corresponds to the "role" API field.

#### `type UpdateJITAccessBodyRolesItemAllowedNetworks` (struct)

```go
type UpdateJITAccessBodyRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}
```

UpdateJITAccessBodyRolesItemAllowedNetworks represents the UpdateJITAccessBodyRolesItem.allowed_networks payload in the Supabase Management API.

**Campos:**

- `AllowedCIDRS` (`[]UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem`) — tag ``json:"allowed_cidrs,omitempty"``: AllowedCIDRS corresponds to the "allowed_cidrs" API field.
- `AllowedCIDRSV6` (`[]UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item`) — tag ``json:"allowed_cidrs_v6,omitempty"``: AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.

#### `type UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem` (struct)

```go
type UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem represents the UpdateJITAccessBodyRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item` (struct)

```go
type UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}
```

UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item represents the UpdateJITAccessBodyRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.

**Campos:**

- `CIDR` (`string`) — tag ``json:"cidr"``: CIDR corresponds to the "cidr" API field.

#### `type UpdatePasswordBody` (struct)

```go
type UpdatePasswordBody struct {
	// Password corresponds to the "password" API field.
	Password Secret `json:"password"`
}
```

UpdatePasswordBody represents the V1UpdatePasswordBody payload in the Supabase Management API.

**Campos:**

- `Password` (`Secret`) — tag ``json:"password"``: Password corresponds to the "password" API field.

#### `type UpdatePasswordResponse` (struct)

```go
type UpdatePasswordResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UpdatePasswordResponse represents the V1UpdatePasswordResponse_Output payload in the Supabase Management API.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x UpdatePasswordResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes UpdatePasswordResponse merged with any unknown fields preserved in Extra.

```go
func (x *UpdatePasswordResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes UpdatePasswordResponse while preserving unknown fields in Extra.

#### `type UpdatePgsodiumConfigBody` (struct)

```go
type UpdatePgsodiumConfigBody struct {
	// RootKey is the pgsodium root key: 32 bytes, hex-encoded (64 characters).
	RootKey Secret `json:"root_key"`
}
```

UpdatePgsodiumConfigBody represents the UpdatePgsodiumConfigBody payload in the Supabase Management API.

**Campos:**

- `RootKey` (`Secret`) — tag ``json:"root_key"``: RootKey is the pgsodium root key: 32 bytes, hex-encoded (64 characters).

#### `type UpdatePostgresConfigBody` (struct)

```go
type UpdatePostgresConfigBody struct {
	// AutovacuumMaxWorkers corresponds to the "autovacuum_max_workers" API field.
	AutovacuumMaxWorkers *int64 `json:"autovacuum_max_workers,omitempty"`
	// AutovacuumWorkMem corresponds to the "autovacuum_work_mem" API field.
	AutovacuumWorkMem *string `json:"autovacuum_work_mem,omitempty"`
	// CheckpointTimeout is default unit: s.
	CheckpointTimeout *string `json:"checkpoint_timeout,omitempty"`
	// CronLogStatement corresponds to the "cron.log_statement" API field.
	CronLogStatement *bool `json:"cron.log_statement,omitempty"`
	// EffectiveCacheSize corresponds to the "effective_cache_size" API field.
	EffectiveCacheSize *string `json:"effective_cache_size,omitempty"`
	// HotStandbyFeedback corresponds to the "hot_standby_feedback" API field.
	HotStandbyFeedback *bool `json:"hot_standby_feedback,omitempty"`
	// LogAutovacuumMinDuration is default unit: ms.
	LogAutovacuumMinDuration *string `json:"log_autovacuum_min_duration,omitempty"`
	// LogCheckpoints corresponds to the "log_checkpoints" API field.
	LogCheckpoints *bool `json:"log_checkpoints,omitempty"`
	// LogConnections corresponds to the "log_connections" API field.
	LogConnections *bool `json:"log_connections,omitempty"`
	// LogDisconnections corresponds to the "log_disconnections" API field.
	LogDisconnections *bool `json:"log_disconnections,omitempty"`
	// LogDuration corresponds to the "log_duration" API field.
	LogDuration *bool `json:"log_duration,omitempty"`
	// LogLockWaits corresponds to the "log_lock_waits" API field.
	LogLockWaits *bool `json:"log_lock_waits,omitempty"`
	// LogRecoveryConflictWaits corresponds to the "log_recovery_conflict_waits" API field.
	LogRecoveryConflictWaits *bool `json:"log_recovery_conflict_waits,omitempty"`
	// LogReplicationCommands corresponds to the "log_replication_commands" API field.
	LogReplicationCommands *bool `json:"log_replication_commands,omitempty"`
	// LogStartupProgressInterval is default unit: ms.
	LogStartupProgressInterval *string `json:"log_startup_progress_interval,omitempty"`
	// LogTempFiles corresponds to the "log_temp_files" API field.
	LogTempFiles *string `json:"log_temp_files,omitempty"`
	// LogicalDecodingWorkMem corresponds to the "logical_decoding_work_mem" API field.
	LogicalDecodingWorkMem *string `json:"logical_decoding_work_mem,omitempty"`
	// MaintenanceWorkMem corresponds to the "maintenance_work_mem" API field.
	MaintenanceWorkMem *string `json:"maintenance_work_mem,omitempty"`
	// MaxConnections corresponds to the "max_connections" API field.
	MaxConnections *int64 `json:"max_connections,omitempty"`
	// MaxLocksPerTransaction corresponds to the "max_locks_per_transaction" API field.
	MaxLocksPerTransaction *int64 `json:"max_locks_per_transaction,omitempty"`
	// MaxLogicalReplicationWorkers corresponds to the "max_logical_replication_workers" API field.
	MaxLogicalReplicationWorkers *int64 `json:"max_logical_replication_workers,omitempty"`
	// MaxParallelMaintenanceWorkers corresponds to the "max_parallel_maintenance_workers" API field.
	MaxParallelMaintenanceWorkers *int64 `json:"max_parallel_maintenance_workers,omitempty"`
	// MaxParallelWorkers corresponds to the "max_parallel_workers" API field.
	MaxParallelWorkers *int64 `json:"max_parallel_workers,omitempty"`
	// MaxParallelWorkersPerGather corresponds to the "max_parallel_workers_per_gather" API field.
	MaxParallelWorkersPerGather *int64 `json:"max_parallel_workers_per_gather,omitempty"`
	// MaxReplicationSlots corresponds to the "max_replication_slots" API field.
	MaxReplicationSlots *int64 `json:"max_replication_slots,omitempty"`
	// MaxSlotWalKeepSize corresponds to the "max_slot_wal_keep_size" API field.
	MaxSlotWalKeepSize *string `json:"max_slot_wal_keep_size,omitempty"`
	// MaxStandbyArchiveDelay corresponds to the "max_standby_archive_delay" API field.
	MaxStandbyArchiveDelay *string `json:"max_standby_archive_delay,omitempty"`
	// MaxStandbyStreamingDelay corresponds to the "max_standby_streaming_delay" API field.
	MaxStandbyStreamingDelay *string `json:"max_standby_streaming_delay,omitempty"`
	// MaxSyncWorkersPerSubscription corresponds to the "max_sync_workers_per_subscription" API field.
	MaxSyncWorkersPerSubscription *int64 `json:"max_sync_workers_per_subscription,omitempty"`
	// MaxWalSenders corresponds to the "max_wal_senders" API field.
	MaxWalSenders *int64 `json:"max_wal_senders,omitempty"`
	// MaxWalSize corresponds to the "max_wal_size" API field.
	MaxWalSize *string `json:"max_wal_size,omitempty"`
	// MaxWorkerProcesses corresponds to the "max_worker_processes" API field.
	MaxWorkerProcesses *int64 `json:"max_worker_processes,omitempty"`
	// PGNetBatchSize corresponds to the "pg_net.batch_size" API field.
	PGNetBatchSize *int64 `json:"pg_net.batch_size,omitempty"`
	// PGStatStatementsMax corresponds to the "pg_stat_statements.max" API field.
	PGStatStatementsMax *int64 `json:"pg_stat_statements.max,omitempty"`
	// RestartDatabase corresponds to the "restart_database" API field.
	RestartDatabase *bool `json:"restart_database,omitempty"`
	// SessionReplicationRole corresponds to the "session_replication_role" API field.
	SessionReplicationRole *string `json:"session_replication_role,omitempty"`
	// SharedBuffers corresponds to the "shared_buffers" API field.
	SharedBuffers *string `json:"shared_buffers,omitempty"`
	// StatementTimeout is default unit: ms.
	StatementTimeout *string `json:"statement_timeout,omitempty"`
	// TrackActivityQuerySize corresponds to the "track_activity_query_size" API field.
	TrackActivityQuerySize *string `json:"track_activity_query_size,omitempty"`
	// TrackCommitTimestamp corresponds to the "track_commit_timestamp" API field.
	TrackCommitTimestamp *bool `json:"track_commit_timestamp,omitempty"`
	// WalKeepSize corresponds to the "wal_keep_size" API field.
	WalKeepSize *string `json:"wal_keep_size,omitempty"`
	// WalSenderTimeout is default unit: ms.
	WalSenderTimeout *string `json:"wal_sender_timeout,omitempty"`
	// WorkMem corresponds to the "work_mem" API field.
	WorkMem *string `json:"work_mem,omitempty"`
}
```

UpdatePostgresConfigBody represents the UpdatePostgresConfigBody payload in the Supabase Management API.

**Campos:**

- `AutovacuumMaxWorkers` (`*int64`) — tag ``json:"autovacuum_max_workers,omitempty"``: AutovacuumMaxWorkers corresponds to the "autovacuum_max_workers" API field.
- `AutovacuumWorkMem` (`*string`) — tag ``json:"autovacuum_work_mem,omitempty"``: AutovacuumWorkMem corresponds to the "autovacuum_work_mem" API field.
- `CheckpointTimeout` (`*string`) — tag ``json:"checkpoint_timeout,omitempty"``: CheckpointTimeout is default unit: s.
- `CronLogStatement` (`*bool`) — tag ``json:"cron.log_statement,omitempty"``: CronLogStatement corresponds to the "cron.log_statement" API field.
- `EffectiveCacheSize` (`*string`) — tag ``json:"effective_cache_size,omitempty"``: EffectiveCacheSize corresponds to the "effective_cache_size" API field.
- `HotStandbyFeedback` (`*bool`) — tag ``json:"hot_standby_feedback,omitempty"``: HotStandbyFeedback corresponds to the "hot_standby_feedback" API field.
- `LogAutovacuumMinDuration` (`*string`) — tag ``json:"log_autovacuum_min_duration,omitempty"``: LogAutovacuumMinDuration is default unit: ms.
- `LogCheckpoints` (`*bool`) — tag ``json:"log_checkpoints,omitempty"``: LogCheckpoints corresponds to the "log_checkpoints" API field.
- `LogConnections` (`*bool`) — tag ``json:"log_connections,omitempty"``: LogConnections corresponds to the "log_connections" API field.
- `LogDisconnections` (`*bool`) — tag ``json:"log_disconnections,omitempty"``: LogDisconnections corresponds to the "log_disconnections" API field.
- `LogDuration` (`*bool`) — tag ``json:"log_duration,omitempty"``: LogDuration corresponds to the "log_duration" API field.
- `LogLockWaits` (`*bool`) — tag ``json:"log_lock_waits,omitempty"``: LogLockWaits corresponds to the "log_lock_waits" API field.
- `LogRecoveryConflictWaits` (`*bool`) — tag ``json:"log_recovery_conflict_waits,omitempty"``: LogRecoveryConflictWaits corresponds to the "log_recovery_conflict_waits" API field.
- `LogReplicationCommands` (`*bool`) — tag ``json:"log_replication_commands,omitempty"``: LogReplicationCommands corresponds to the "log_replication_commands" API field.
- `LogStartupProgressInterval` (`*string`) — tag ``json:"log_startup_progress_interval,omitempty"``: LogStartupProgressInterval is default unit: ms.
- `LogTempFiles` (`*string`) — tag ``json:"log_temp_files,omitempty"``: LogTempFiles corresponds to the "log_temp_files" API field.
- `LogicalDecodingWorkMem` (`*string`) — tag ``json:"logical_decoding_work_mem,omitempty"``: LogicalDecodingWorkMem corresponds to the "logical_decoding_work_mem" API field.
- `MaintenanceWorkMem` (`*string`) — tag ``json:"maintenance_work_mem,omitempty"``: MaintenanceWorkMem corresponds to the "maintenance_work_mem" API field.
- `MaxConnections` (`*int64`) — tag ``json:"max_connections,omitempty"``: MaxConnections corresponds to the "max_connections" API field.
- `MaxLocksPerTransaction` (`*int64`) — tag ``json:"max_locks_per_transaction,omitempty"``: MaxLocksPerTransaction corresponds to the "max_locks_per_transaction" API field.
- `MaxLogicalReplicationWorkers` (`*int64`) — tag ``json:"max_logical_replication_workers,omitempty"``: MaxLogicalReplicationWorkers corresponds to the "max_logical_replication_workers" API field.
- `MaxParallelMaintenanceWorkers` (`*int64`) — tag ``json:"max_parallel_maintenance_workers,omitempty"``: MaxParallelMaintenanceWorkers corresponds to the "max_parallel_maintenance_workers" API field.
- `MaxParallelWorkers` (`*int64`) — tag ``json:"max_parallel_workers,omitempty"``: MaxParallelWorkers corresponds to the "max_parallel_workers" API field.
- `MaxParallelWorkersPerGather` (`*int64`) — tag ``json:"max_parallel_workers_per_gather,omitempty"``: MaxParallelWorkersPerGather corresponds to the "max_parallel_workers_per_gather" API field.
- `MaxReplicationSlots` (`*int64`) — tag ``json:"max_replication_slots,omitempty"``: MaxReplicationSlots corresponds to the "max_replication_slots" API field.
- `MaxSlotWalKeepSize` (`*string`) — tag ``json:"max_slot_wal_keep_size,omitempty"``: MaxSlotWalKeepSize corresponds to the "max_slot_wal_keep_size" API field.
- `MaxStandbyArchiveDelay` (`*string`) — tag ``json:"max_standby_archive_delay,omitempty"``: MaxStandbyArchiveDelay corresponds to the "max_standby_archive_delay" API field.
- `MaxStandbyStreamingDelay` (`*string`) — tag ``json:"max_standby_streaming_delay,omitempty"``: MaxStandbyStreamingDelay corresponds to the "max_standby_streaming_delay" API field.
- `MaxSyncWorkersPerSubscription` (`*int64`) — tag ``json:"max_sync_workers_per_subscription,omitempty"``: MaxSyncWorkersPerSubscription corresponds to the "max_sync_workers_per_subscription" API field.
- `MaxWalSenders` (`*int64`) — tag ``json:"max_wal_senders,omitempty"``: MaxWalSenders corresponds to the "max_wal_senders" API field.
- `MaxWalSize` (`*string`) — tag ``json:"max_wal_size,omitempty"``: MaxWalSize corresponds to the "max_wal_size" API field.
- `MaxWorkerProcesses` (`*int64`) — tag ``json:"max_worker_processes,omitempty"``: MaxWorkerProcesses corresponds to the "max_worker_processes" API field.
- `PGNetBatchSize` (`*int64`) — tag ``json:"pg_net.batch_size,omitempty"``: PGNetBatchSize corresponds to the "pg_net.batch_size" API field.
- `PGStatStatementsMax` (`*int64`) — tag ``json:"pg_stat_statements.max,omitempty"``: PGStatStatementsMax corresponds to the "pg_stat_statements.max" API field.
- `RestartDatabase` (`*bool`) — tag ``json:"restart_database,omitempty"``: RestartDatabase corresponds to the "restart_database" API field.
- `SessionReplicationRole` (`*string`) — tag ``json:"session_replication_role,omitempty"``: SessionReplicationRole corresponds to the "session_replication_role" API field.
- `SharedBuffers` (`*string`) — tag ``json:"shared_buffers,omitempty"``: SharedBuffers corresponds to the "shared_buffers" API field.
- `StatementTimeout` (`*string`) — tag ``json:"statement_timeout,omitempty"``: StatementTimeout is default unit: ms.
- `TrackActivityQuerySize` (`*string`) — tag ``json:"track_activity_query_size,omitempty"``: TrackActivityQuerySize corresponds to the "track_activity_query_size" API field.
- `TrackCommitTimestamp` (`*bool`) — tag ``json:"track_commit_timestamp,omitempty"``: TrackCommitTimestamp corresponds to the "track_commit_timestamp" API field.
- `WalKeepSize` (`*string`) — tag ``json:"wal_keep_size,omitempty"``: WalKeepSize corresponds to the "wal_keep_size" API field.
- `WalSenderTimeout` (`*string`) — tag ``json:"wal_sender_timeout,omitempty"``: WalSenderTimeout is default unit: ms.
- `WorkMem` (`*string`) — tag ``json:"work_mem,omitempty"``: WorkMem corresponds to the "work_mem" API field.

#### `type UpdatePostgrestConfigBody` (struct)

```go
type UpdatePostgrestConfigBody struct {
	// DBExtraSearchPath corresponds to the "db_extra_search_path" API field.
	DBExtraSearchPath *string `json:"db_extra_search_path,omitempty"`
	// DBPool corresponds to the "db_pool" API field.
	DBPool *int64 `json:"db_pool,omitempty"`
	// DBPoolAcquisitionTimeout corresponds to the "db_pool_acquisition_timeout" API field.
	DBPoolAcquisitionTimeout *int64 `json:"db_pool_acquisition_timeout,omitempty"`
	// DBPoolMaxIdletime corresponds to the "db_pool_max_idletime" API field.
	DBPoolMaxIdletime *int64 `json:"db_pool_max_idletime,omitempty"`
	// DBPoolMaxLifetime corresponds to the "db_pool_max_lifetime" API field.
	DBPoolMaxLifetime *int64 `json:"db_pool_max_lifetime,omitempty"`
	// DBSchema corresponds to the "db_schema" API field.
	DBSchema *string `json:"db_schema,omitempty"`
	// MaxRows corresponds to the "max_rows" API field.
	MaxRows *int64 `json:"max_rows,omitempty"`
}
```

UpdatePostgrestConfigBody represents the V1UpdatePostgrestConfigBody payload in the Supabase Management API.

**Campos:**

- `DBExtraSearchPath` (`*string`) — tag ``json:"db_extra_search_path,omitempty"``: DBExtraSearchPath corresponds to the "db_extra_search_path" API field.
- `DBPool` (`*int64`) — tag ``json:"db_pool,omitempty"``: DBPool corresponds to the "db_pool" API field.
- `DBPoolAcquisitionTimeout` (`*int64`) — tag ``json:"db_pool_acquisition_timeout,omitempty"``: DBPoolAcquisitionTimeout corresponds to the "db_pool_acquisition_timeout" API field.
- `DBPoolMaxIdletime` (`*int64`) — tag ``json:"db_pool_max_idletime,omitempty"``: DBPoolMaxIdletime corresponds to the "db_pool_max_idletime" API field.
- `DBPoolMaxLifetime` (`*int64`) — tag ``json:"db_pool_max_lifetime,omitempty"``: DBPoolMaxLifetime corresponds to the "db_pool_max_lifetime" API field.
- `DBSchema` (`*string`) — tag ``json:"db_schema,omitempty"``: DBSchema corresponds to the "db_schema" API field.
- `MaxRows` (`*int64`) — tag ``json:"max_rows,omitempty"``: MaxRows corresponds to the "max_rows" API field.

#### `type UpdateProjectBody` (struct)

```go
type UpdateProjectBody struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}
```

UpdateProjectBody represents the V1UpdateProjectBody payload in the Supabase Management API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name corresponds to the "name" API field.

#### `type UpdateProviderBody` (struct)

```go
type UpdateProviderBody struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *UpdateProviderBodyAttributeMapping `json:"attribute_mapping,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []string `json:"domains,omitempty"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL *string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML *string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat *string `json:"name_id_format,omitempty"`
}
```

UpdateProviderBody represents the UpdateProviderBody payload in the Supabase Management API.

**Campos:**

- `AttributeMapping` (`*UpdateProviderBodyAttributeMapping`) — tag ``json:"attribute_mapping,omitempty"``: AttributeMapping corresponds to the "attribute_mapping" API field.
- `Domains` (`[]string`) — tag ``json:"domains,omitempty"``: Domains corresponds to the "domains" API field.
- `MetadataURL` (`*string`) — tag ``json:"metadata_url,omitempty"``: MetadataURL corresponds to the "metadata_url" API field.
- `MetadataXML` (`*string`) — tag ``json:"metadata_xml,omitempty"``: MetadataXML corresponds to the "metadata_xml" API field.
- `NameIDFormat` (`*string`) — tag ``json:"name_id_format,omitempty"``: NameIDFormat corresponds to the "name_id_format" API field.

#### `type UpdateProviderBodyAttributeMapping` (struct)

```go
type UpdateProviderBodyAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]UpdateProviderBodyAttributeMappingKeysValue `json:"keys"`
}
```

UpdateProviderBodyAttributeMapping represents the UpdateProviderBody.attribute_mapping payload in the Supabase Management API.

**Campos:**

- `Keys` (`map[string]UpdateProviderBodyAttributeMappingKeysValue`) — tag ``json:"keys"``: Keys corresponds to the "keys" API field.

#### `type UpdateProviderBodyAttributeMappingKeysValue` (struct)

```go
type UpdateProviderBodyAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array *bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}
```

UpdateProviderBodyAttributeMappingKeysValue represents the UpdateProviderBodyAttributeMapping.keysValue payload in the Supabase Management API.

**Campos:**

- `Array` (`*bool`) — tag ``json:"array,omitempty"``: Array corresponds to the "array" API field.
- `Default` (`json.RawMessage`) — tag ``json:"default,omitempty"``: Default corresponds to the "default" API field.
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Names` (`[]string`) — tag ``json:"names,omitempty"``: Names corresponds to the "names" API field.

#### `type UpdateProviderResponse` (struct)

```go
type UpdateProviderResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []UpdateProviderResponseDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *UpdateProviderResponseSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UpdateProviderResponse represents the UpdateProviderResponse_Output payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domains` (`[]UpdateProviderResponseDomainsItem`) — tag ``json:"domains,omitempty"``: Domains corresponds to the "domains" API field.
- `ID` (`string`) — tag ``json:"id"``: ID corresponds to the "id" API field.
- `SAML` (`*UpdateProviderResponseSAML`) — tag ``json:"saml,omitempty"``: SAML corresponds to the "saml" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x UpdateProviderResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes UpdateProviderResponse merged with any unknown fields preserved in Extra.

```go
func (x *UpdateProviderResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes UpdateProviderResponse while preserving unknown fields in Extra.

#### `type UpdateProviderResponseDomainsItem` (struct)

```go
type UpdateProviderResponseDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}
```

UpdateProviderResponseDomainsItem represents the UpdateProviderResponse.domainsItem payload in the Supabase Management API.

**Campos:**

- `CreatedAt` (`string`) — tag ``json:"created_at,omitempty"``: CreatedAt corresponds to the "created_at" API field.
- `Domain` (`string`) — tag ``json:"domain,omitempty"``: Domain corresponds to the "domain" API field.
- `UpdatedAt` (`string`) — tag ``json:"updated_at,omitempty"``: UpdatedAt corresponds to the "updated_at" API field.

#### `type UpdateProviderResponseSAML` (struct)

```go
type UpdateProviderResponseSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *UpdateProviderResponseSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}
```

UpdateProviderResponseSAML represents the UpdateProviderResponse.saml payload in the Supabase Management API.

**Campos:**

- `AttributeMapping` (`*UpdateProviderResponseSAMLAttributeMapping`) — tag ``json:"attribute_mapping,omitempty"``: AttributeMapping corresponds to the "attribute_mapping" API field.
- `EntityID` (`string`) — tag ``json:"entity_id"``: EntityID corresponds to the "entity_id" API field.
- `MetadataURL` (`string`) — tag ``json:"metadata_url,omitempty"``: MetadataURL corresponds to the "metadata_url" API field.
- `MetadataXML` (`string`) — tag ``json:"metadata_xml,omitempty"``: MetadataXML corresponds to the "metadata_xml" API field.
- `NameIDFormat` (`string`) — tag ``json:"name_id_format,omitempty"``: NameIDFormat corresponds to the "name_id_format" API field.

#### `type UpdateProviderResponseSAMLAttributeMapping` (struct)

```go
type UpdateProviderResponseSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]UpdateProviderResponseSAMLAttributeMappingKeysValue `json:"keys"`
}
```

UpdateProviderResponseSAMLAttributeMapping represents the UpdateProviderResponseSAML.attribute_mapping payload in the Supabase Management API.

**Campos:**

- `Keys` (`map[string]UpdateProviderResponseSAMLAttributeMappingKeysValue`) — tag ``json:"keys"``: Keys corresponds to the "keys" API field.

#### `type UpdateProviderResponseSAMLAttributeMappingKeysValue` (struct)

```go
type UpdateProviderResponseSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}
```

UpdateProviderResponseSAMLAttributeMappingKeysValue represents the UpdateProviderResponseSAMLAttributeMapping.keysValue payload in the Supabase Management API.

**Campos:**

- `Array` (`bool`) — tag ``json:"array,omitempty"``: Array corresponds to the "array" API field.
- `Default` (`json.RawMessage`) — tag ``json:"default,omitempty"``: Default corresponds to the "default" API field.
- `Name` (`string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Names` (`[]string`) — tag ``json:"names,omitempty"``: Names corresponds to the "names" API field.

#### `type UpdateRealtimeConfigBody` (struct)

```go
type UpdateRealtimeConfigBody struct {
	// ConnectionPool is sets connection pool size for Realtime Authorization.
	ConnectionPool *int64 `json:"connection_pool,omitempty"`
	// MaxBytesPerSecond is sets maximum number of bytes per second rate per channel limit.
	MaxBytesPerSecond *int64 `json:"max_bytes_per_second,omitempty"`
	// MaxChannelsPerClient is sets maximum number of channels per client rate limit.
	MaxChannelsPerClient *int64 `json:"max_channels_per_client,omitempty"`
	// MaxConcurrentUsers is sets maximum number of concurrent users rate limit.
	MaxConcurrentUsers *int64 `json:"max_concurrent_users,omitempty"`
	// MaxEventsPerSecond is sets maximum number of events per second rate per channel limit.
	MaxEventsPerSecond *int64 `json:"max_events_per_second,omitempty"`
	// MaxJoinsPerSecond is sets maximum number of joins per second rate limit.
	MaxJoinsPerSecond *int64 `json:"max_joins_per_second,omitempty"`
	// MaxPayloadSizeInKB is sets maximum number of payload size in KB rate limit.
	MaxPayloadSizeInKB *int64 `json:"max_payload_size_in_kb,omitempty"`
	// MaxPresenceEventsPerSecond is sets maximum number of presence events per second rate limit.
	MaxPresenceEventsPerSecond *int64 `json:"max_presence_events_per_second,omitempty"`
	// PostgresChangesPool is sets connection pool size used to create Postgres Changes subscriptions.
	PostgresChangesPool *int64 `json:"postgres_changes_pool,omitempty"`
	// PresenceEnabled is whether to enable presence.
	PresenceEnabled *bool `json:"presence_enabled,omitempty"`
	// PrivateOnly is whether to only allow private channels.
	PrivateOnly *bool `json:"private_only,omitempty"`
	// Suspend is disables the Realtime service for this project when true. Set to false to re-enable it.
	Suspend *bool `json:"suspend,omitempty"`
}
```

UpdateRealtimeConfigBody represents the UpdateRealtimeConfigBody payload in the Supabase Management API.

**Campos:**

- `ConnectionPool` (`*int64`) — tag ``json:"connection_pool,omitempty"``: ConnectionPool is sets connection pool size for Realtime Authorization.
- `MaxBytesPerSecond` (`*int64`) — tag ``json:"max_bytes_per_second,omitempty"``: MaxBytesPerSecond is sets maximum number of bytes per second rate per channel limit.
- `MaxChannelsPerClient` (`*int64`) — tag ``json:"max_channels_per_client,omitempty"``: MaxChannelsPerClient is sets maximum number of channels per client rate limit.
- `MaxConcurrentUsers` (`*int64`) — tag ``json:"max_concurrent_users,omitempty"``: MaxConcurrentUsers is sets maximum number of concurrent users rate limit.
- `MaxEventsPerSecond` (`*int64`) — tag ``json:"max_events_per_second,omitempty"``: MaxEventsPerSecond is sets maximum number of events per second rate per channel limit.
- `MaxJoinsPerSecond` (`*int64`) — tag ``json:"max_joins_per_second,omitempty"``: MaxJoinsPerSecond is sets maximum number of joins per second rate limit.
- `MaxPayloadSizeInKB` (`*int64`) — tag ``json:"max_payload_size_in_kb,omitempty"``: MaxPayloadSizeInKB is sets maximum number of payload size in KB rate limit.
- `MaxPresenceEventsPerSecond` (`*int64`) — tag ``json:"max_presence_events_per_second,omitempty"``: MaxPresenceEventsPerSecond is sets maximum number of presence events per second rate limit.
- `PostgresChangesPool` (`*int64`) — tag ``json:"postgres_changes_pool,omitempty"``: PostgresChangesPool is sets connection pool size used to create Postgres Changes subscriptions.
- `PresenceEnabled` (`*bool`) — tag ``json:"presence_enabled,omitempty"``: PresenceEnabled is whether to enable presence.
- `PrivateOnly` (`*bool`) — tag ``json:"private_only,omitempty"``: PrivateOnly is whether to only allow private channels.
- `Suspend` (`*bool`) — tag ``json:"suspend,omitempty"``: Suspend is disables the Realtime service for this project when true. Set to false to re-enable it.

#### `type UpdateRunStatusBody` (struct)

```go
type UpdateRunStatusBody struct {
	// APIErrors is management API errors of the run so far. For each step whose status is in the request, these replace its stored errors, or clear them if none are listed. Errors of a step without a status in the request are ignored.
	APIErrors []ActionRunAPIError `json:"api_errors,omitempty"`
	// Clone corresponds to the "clone" API field.
	Clone *string `json:"clone,omitempty"`
	// Configure corresponds to the "configure" API field.
	Configure *string `json:"configure,omitempty"`
	// Deploy corresponds to the "deploy" API field.
	Deploy *string `json:"deploy,omitempty"`
	// Health corresponds to the "health" API field.
	Health *string `json:"health,omitempty"`
	// Migrate corresponds to the "migrate" API field.
	Migrate *string `json:"migrate,omitempty"`
	// Pull corresponds to the "pull" API field.
	Pull *string `json:"pull,omitempty"`
	// Seed corresponds to the "seed" API field.
	Seed *string `json:"seed,omitempty"`
}
```

UpdateRunStatusBody represents the UpdateRunStatusBody payload in the Supabase Management API.

**Campos:**

- `APIErrors` (`[]ActionRunAPIError`) — tag ``json:"api_errors,omitempty"``: APIErrors is management API errors of the run so far. For each step whose status is in the request, these replace its stored errors, or clear them if none are listed. Errors of a step without a status in the request are ignored.
- `Clone` (`*string`) — tag ``json:"clone,omitempty"``: Clone corresponds to the "clone" API field.
- `Configure` (`*string`) — tag ``json:"configure,omitempty"``: Configure corresponds to the "configure" API field.
- `Deploy` (`*string`) — tag ``json:"deploy,omitempty"``: Deploy corresponds to the "deploy" API field.
- `Health` (`*string`) — tag ``json:"health,omitempty"``: Health corresponds to the "health" API field.
- `Migrate` (`*string`) — tag ``json:"migrate,omitempty"``: Migrate corresponds to the "migrate" API field.
- `Pull` (`*string`) — tag ``json:"pull,omitempty"``: Pull corresponds to the "pull" API field.
- `Seed` (`*string`) — tag ``json:"seed,omitempty"``: Seed corresponds to the "seed" API field.

#### `type UpdateRunStatusResponse` (struct)

```go
type UpdateRunStatusResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UpdateRunStatusResponse represents the UpdateRunStatusResponse_Output payload in the Supabase Management API.

**Campos:**

- `Message` (`string`) — tag ``json:"message"``: Message corresponds to the "message" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x UpdateRunStatusResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes UpdateRunStatusResponse merged with any unknown fields preserved in Extra.

```go
func (x *UpdateRunStatusResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes UpdateRunStatusResponse while preserving unknown fields in Extra.

#### `type UpdateSigningKeyBody` (struct)

```go
type UpdateSigningKeyBody struct {
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
}
```

UpdateSigningKeyBody represents the UpdateSigningKeyBody payload in the Supabase Management API.

**Campos:**

- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.

#### `type UpdateStorageConfigBody` (struct)

```go
type UpdateStorageConfigBody struct {
	// External corresponds to the "external" API field.
	External *UpdateStorageConfigBodyExternal `json:"external,omitempty"`
	// Features corresponds to the "features" API field.
	Features *UpdateStorageConfigBodyFeatures `json:"features,omitempty"`
	// FileSizeLimit corresponds to the "fileSizeLimit" API field.
	FileSizeLimit *int64 `json:"fileSizeLimit,omitempty"`
}
```

UpdateStorageConfigBody represents the UpdateStorageConfigBody payload in the Supabase Management API.

**Campos:**

- `External` (`*UpdateStorageConfigBodyExternal`) — tag ``json:"external,omitempty"``: External corresponds to the "external" API field.
- `Features` (`*UpdateStorageConfigBodyFeatures`) — tag ``json:"features,omitempty"``: Features corresponds to the "features" API field.
- `FileSizeLimit` (`*int64`) — tag ``json:"fileSizeLimit,omitempty"``: FileSizeLimit corresponds to the "fileSizeLimit" API field.

#### `type UpdateStorageConfigBodyExternal` (struct)

```go
type UpdateStorageConfigBodyExternal struct {
	// UpstreamTarget corresponds to the "upstreamTarget" API field.
	UpstreamTarget string `json:"upstreamTarget"`
}
```

UpdateStorageConfigBodyExternal represents the UpdateStorageConfigBody.external payload in the Supabase Management API.

**Campos:**

- `UpstreamTarget` (`string`) — tag ``json:"upstreamTarget"``: UpstreamTarget corresponds to the "upstreamTarget" API field.

#### `type UpdateStorageConfigBodyFeatures` (struct)

```go
type UpdateStorageConfigBodyFeatures struct {
	// IcebergCatalog corresponds to the "icebergCatalog" API field.
	IcebergCatalog *UpdateStorageConfigBodyFeaturesIcebergCatalog `json:"icebergCatalog,omitempty"`
	// ImageTransformation corresponds to the "imageTransformation" API field.
	ImageTransformation *UpdateStorageConfigBodyFeaturesImageTransformation `json:"imageTransformation,omitempty"`
	// PurgeCache corresponds to the "purgeCache" API field.
	PurgeCache *UpdateStorageConfigBodyFeaturesPurgeCache `json:"purgeCache,omitempty"`
	// S3Protocol corresponds to the "s3Protocol" API field.
	S3Protocol *UpdateStorageConfigBodyFeaturesS3Protocol `json:"s3Protocol,omitempty"`
	// VectorBuckets corresponds to the "vectorBuckets" API field.
	VectorBuckets *UpdateStorageConfigBodyFeaturesVectorBuckets `json:"vectorBuckets,omitempty"`
}
```

UpdateStorageConfigBodyFeatures represents the UpdateStorageConfigBody.features payload in the Supabase Management API.

**Campos:**

- `IcebergCatalog` (`*UpdateStorageConfigBodyFeaturesIcebergCatalog`) — tag ``json:"icebergCatalog,omitempty"``: IcebergCatalog corresponds to the "icebergCatalog" API field.
- `ImageTransformation` (`*UpdateStorageConfigBodyFeaturesImageTransformation`) — tag ``json:"imageTransformation,omitempty"``: ImageTransformation corresponds to the "imageTransformation" API field.
- `PurgeCache` (`*UpdateStorageConfigBodyFeaturesPurgeCache`) — tag ``json:"purgeCache,omitempty"``: PurgeCache corresponds to the "purgeCache" API field.
- `S3Protocol` (`*UpdateStorageConfigBodyFeaturesS3Protocol`) — tag ``json:"s3Protocol,omitempty"``: S3Protocol corresponds to the "s3Protocol" API field.
- `VectorBuckets` (`*UpdateStorageConfigBodyFeaturesVectorBuckets`) — tag ``json:"vectorBuckets,omitempty"``: VectorBuckets corresponds to the "vectorBuckets" API field.

#### `type UpdateStorageConfigBodyFeaturesIcebergCatalog` (struct)

```go
type UpdateStorageConfigBodyFeaturesIcebergCatalog struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// MaxCatalogs corresponds to the "maxCatalogs" API field.
	MaxCatalogs int64 `json:"maxCatalogs"`
	// MaxNamespaces corresponds to the "maxNamespaces" API field.
	MaxNamespaces int64 `json:"maxNamespaces"`
	// MaxTables corresponds to the "maxTables" API field.
	MaxTables int64 `json:"maxTables"`
}
```

UpdateStorageConfigBodyFeaturesIcebergCatalog represents the UpdateStorageConfigBodyFeatures.icebergCatalog payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.
- `MaxCatalogs` (`int64`) — tag ``json:"maxCatalogs"``: MaxCatalogs corresponds to the "maxCatalogs" API field.
- `MaxNamespaces` (`int64`) — tag ``json:"maxNamespaces"``: MaxNamespaces corresponds to the "maxNamespaces" API field.
- `MaxTables` (`int64`) — tag ``json:"maxTables"``: MaxTables corresponds to the "maxTables" API field.

#### `type UpdateStorageConfigBodyFeaturesImageTransformation` (struct)

```go
type UpdateStorageConfigBodyFeaturesImageTransformation struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}
```

UpdateStorageConfigBodyFeaturesImageTransformation represents the UpdateStorageConfigBodyFeatures.imageTransformation payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.

#### `type UpdateStorageConfigBodyFeaturesPurgeCache` (struct)

```go
type UpdateStorageConfigBodyFeaturesPurgeCache struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}
```

UpdateStorageConfigBodyFeaturesPurgeCache represents the UpdateStorageConfigBodyFeatures.purgeCache payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.

#### `type UpdateStorageConfigBodyFeaturesS3Protocol` (struct)

```go
type UpdateStorageConfigBodyFeaturesS3Protocol struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}
```

UpdateStorageConfigBodyFeaturesS3Protocol represents the UpdateStorageConfigBodyFeatures.s3Protocol payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.

#### `type UpdateStorageConfigBodyFeaturesVectorBuckets` (struct)

```go
type UpdateStorageConfigBodyFeaturesVectorBuckets struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// MaxBuckets corresponds to the "maxBuckets" API field.
	MaxBuckets int64 `json:"maxBuckets"`
	// MaxIndexes corresponds to the "maxIndexes" API field.
	MaxIndexes int64 `json:"maxIndexes"`
}
```

UpdateStorageConfigBodyFeaturesVectorBuckets represents the UpdateStorageConfigBodyFeatures.vectorBuckets payload in the Supabase Management API.

**Campos:**

- `Enabled` (`bool`) — tag ``json:"enabled"``: Enabled corresponds to the "enabled" API field.
- `MaxBuckets` (`int64`) — tag ``json:"maxBuckets"``: MaxBuckets corresponds to the "maxBuckets" API field.
- `MaxIndexes` (`int64`) — tag ``json:"maxIndexes"``: MaxIndexes corresponds to the "maxIndexes" API field.

#### `type UpdateSupavisorConfigBody` (struct)

```go
type UpdateSupavisorConfigBody struct {
	// DefaultPoolSize corresponds to the "default_pool_size" API field.
	DefaultPoolSize *int64 `json:"default_pool_size,omitempty"`
	// PoolMode is dedicated pooler mode for the project.
	PoolMode *string `json:"pool_mode,omitempty"`
}
```

UpdateSupavisorConfigBody represents the UpdateSupavisorConfigBody payload in the Supabase Management API.

**Campos:**

- `DefaultPoolSize` (`*int64`) — tag ``json:"default_pool_size,omitempty"``: DefaultPoolSize corresponds to the "default_pool_size" API field.
- `PoolMode` (`*string`) — tag ``json:"pool_mode,omitempty"``: PoolMode is dedicated pooler mode for the project.

#### `type UpdateSupavisorConfigResponse` (struct)

```go
type UpdateSupavisorConfigResponse struct {
	// DefaultPoolSize corresponds to the "default_pool_size" API field.
	DefaultPoolSize int64 `json:"default_pool_size,omitempty"`
	// PoolMode corresponds to the "pool_mode" API field.
	PoolMode string `json:"pool_mode"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

UpdateSupavisorConfigResponse represents the UpdateSupavisorConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `DefaultPoolSize` (`int64`) — tag ``json:"default_pool_size,omitempty"``: DefaultPoolSize corresponds to the "default_pool_size" API field.
- `PoolMode` (`string`) — tag ``json:"pool_mode"``: PoolMode corresponds to the "pool_mode" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x UpdateSupavisorConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes UpdateSupavisorConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *UpdateSupavisorConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes UpdateSupavisorConfigResponse while preserving unknown fields in Extra.

#### `type UpgradeDatabaseBody` (struct)

```go
type UpgradeDatabaseBody struct {
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel *string `json:"release_channel,omitempty"`
	// TargetVersion corresponds to the "target_version" API field.
	TargetVersion string `json:"target_version"`
}
```

UpgradeDatabaseBody represents the UpgradeDatabaseBody payload in the Supabase Management API.

**Campos:**

- `ReleaseChannel` (`*string`) — tag ``json:"release_channel,omitempty"``: ReleaseChannel corresponds to the "release_channel" API field.
- `TargetVersion` (`string`) — tag ``json:"target_version"``: TargetVersion corresponds to the "target_version" API field.

#### `type UpsertMigrationBody` (struct)

```go
type UpsertMigrationBody struct {
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Query corresponds to the "query" API field.
	Query string `json:"query"`
	// Rollback corresponds to the "rollback" API field.
	Rollback *string `json:"rollback,omitempty"`
}
```

UpsertMigrationBody represents the V1UpsertMigrationBody payload in the Supabase Management API.

**Campos:**

- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name corresponds to the "name" API field.
- `Query` (`string`) — tag ``json:"query"``: Query corresponds to the "query" API field.
- `Rollback` (`*string`) — tag ``json:"rollback,omitempty"``: Rollback corresponds to the "rollback" API field.

#### `type VanitySubdomainBody` (struct)

```go
type VanitySubdomainBody struct {
	// VanitySubdomain corresponds to the "vanity_subdomain" API field.
	VanitySubdomain string `json:"vanity_subdomain"`
}
```

VanitySubdomainBody represents the VanitySubdomainBody payload in the Supabase Management API.

**Campos:**

- `VanitySubdomain` (`string`) — tag ``json:"vanity_subdomain"``: VanitySubdomain corresponds to the "vanity_subdomain" API field.

#### `type VanitySubdomainConfigResponse` (struct)

```go
type VanitySubdomainConfigResponse struct {
	// CustomDomain corresponds to the "custom_domain" API field.
	CustomDomain string `json:"custom_domain,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}
```

VanitySubdomainConfigResponse represents the VanitySubdomainConfigResponse_Output payload in the Supabase Management API.

**Campos:**

- `CustomDomain` (`string`) — tag ``json:"custom_domain,omitempty"``: CustomDomain corresponds to the "custom_domain" API field.
- `Status` (`string`) — tag ``json:"status"``: Status corresponds to the "status" API field.
- `Extra` (`map[string]json.RawMessage`) — tag ``json:"-"``: Extra preserves unknown JSON fields returned by the API across round-trips.

**Métodos:**

```go
func (x VanitySubdomainConfigResponse) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON encodes VanitySubdomainConfigResponse merged with any unknown fields preserved in Extra.

```go
func (x *VanitySubdomainConfigResponse) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON decodes VanitySubdomainConfigResponse while preserving unknown fields in Extra.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/supabase/examples/basic"
```

Command basic demonstrates using ManagementClient, QueuesClient, and
FunctionsClient against a Supabase deployment.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/supabase/examples/oauth2"
```

Command oauth2 demonstrates using ManagementClient with an OAuth 2.0
TokenSource via TokenAuth.

## Pacote `supabasetest`

```go
import "github.com/promovaweb/go-sdk/connectors/supabase/supabasetest"
```

Package supabasetest provides strict in-memory fake HTTP servers for
testing applications that use github.com/promovaweb/go-sdk/connectors/supabase without
network access or live Supabase credentials.

It supports all three SDK surfaces with credential isolation checks:

  - Management API (/v1/...) with Bearer PAT/OAuth verification.
  - Supabase Queues (/rest/v1/rpc/*) with pgmq_public profile and apikey checks.
  - Edge Functions (/functions/v1/{slug}) with apikey and custom handler hooks.

### Tipos

#### `type Option` (named)

```go
type Option func(*Server)
```

Option configures a fake [Server].

**Construtores:**

```go
func WithAPIKey(key string) Option
```

- **Parâmetros:** `key string`
- **Retornos:** `Option`

WithAPIKey sets the expected project apikey header for Queues and Functions.

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the server clock used for queue visibility timeouts.

```go
func WithManagementToken(token string) Option
```

- **Parâmetros:** `token string`
- **Retornos:** `Option`

WithManagementToken sets the expected Management API Bearer token.

```go
func WithUserToken(jwt string) Option
```

- **Parâmetros:** `jwt string`
- **Retornos:** `Option`

WithUserToken sets the expected user JWT in Authorization: Bearer for project
endpoints.

#### `type Server` (struct)

```go
type Server struct {
	// srv is the underlying httptest server.
	srv *httptest.Server

	// mu protects all mutable server state.
	mu sync.Mutex
	// managementToken is the expected Bearer token for /v1/* endpoints.
	managementToken string
	// apiKey is the expected apikey header for /rest/v1/rpc/* and /functions/v1/*.
	apiKey string
	// userToken, when non-empty, is the expected Bearer JWT for project endpoints.
	userToken string
	// projects stores fake Management API projects keyed by ref.
	projects map[string]supabase.ProjectWithDatabaseResponse
	// queues stores in-memory pgmq_public queues keyed by queue name.
	queues map[string]*fakeQueue
	// nextMsgID is the monotonically increasing queue message ID counter.
	nextMsgID int64
	// funcHandlers stores custom Edge Function handlers keyed by slug.
	funcHandlers map[string]http.HandlerFunc
	// customHandler, when set, handles requests before built-in routes.
	customHandler http.HandlerFunc
	// now supplies the server clock for deterministic queue visibility timeouts.
	now func() time.Time
}
```

Server is a strict in-memory fake Supabase HTTP server supporting the
Management API, Supabase Queues (pgmq_public), and Edge Functions.

**Construtores:**

```go
func NewServer(opts ...Option) *Server
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Server`

NewServer starts a new in-memory fake Supabase [Server]. Call [Server.Close]
when done.

**Métodos:**

```go
func (s *Server) Close()
```

Close shuts down the fake server.

```go
func (s *Server) FunctionsClient(opts ...supabase.ProjectOption) (*supabase.FunctionsClient, error)
```

- **Parâmetros:** `opts ...supabase.ProjectOption`
- **Retornos:** `*supabase.FunctionsClient`, `error`

FunctionsClient returns a [*supabase.FunctionsClient] pointed at s.

```go
func (s *Server) HandleFunction(slug string, h http.HandlerFunc)
```

- **Parâmetros:** `slug string`, `h http.HandlerFunc`

HandleFunction registers a handler for /functions/v1/{slug}.

```go
func (s *Server) ManagementClient(opts ...supabase.ManagementOption) (*supabase.ManagementClient, error)
```

- **Parâmetros:** `opts ...supabase.ManagementOption`
- **Retornos:** `*supabase.ManagementClient`, `error`

ManagementClient returns a [*supabase.ManagementClient] pointed at s.

```go
func (s *Server) QueuesClient(opts ...supabase.ProjectOption) (*supabase.QueuesClient, error)
```

- **Parâmetros:** `opts ...supabase.ProjectOption`
- **Retornos:** `*supabase.QueuesClient`, `error`

QueuesClient returns a [*supabase.QueuesClient] pointed at s.

```go
func (s *Server) SeedProject(p supabase.ProjectWithDatabaseResponse)
```

- **Parâmetros:** `p supabase.ProjectWithDatabaseResponse`

SeedProject inserts or updates a project in the fake Management API store.

```go
func (s *Server) SetHandler(h http.HandlerFunc)
```

- **Parâmetros:** `h http.HandlerFunc`

SetHandler installs a custom handler evaluated before built-in routes.
Pass nil to clear it.

```go
func (s *Server) URL() string
```

- **Retornos:** `string`

URL returns the base URL of the fake server.

