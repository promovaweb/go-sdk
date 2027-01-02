# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 7 tipo(s), 5 função(ões), 6 método(s), 3 constante(s), 7 variável(is)

## Pacote `cloudflare`

```go
import "github.com/promovaweb/go-sdk/infra/workflow/store/cloudflare"
```

Package cloudflare provides a Cloudflare Workers KV implementation of
workflow.StateStore and a REST client for Cloudflare Workflows instances,
built exclusively on the Go standard library and github.com/promovaweb/go-sdk/workflow.

### Constantes

- `DefaultBaseURL` = `"https://api.cloudflare.com/client/v4"`: DefaultBaseURL is the default Cloudflare REST API v4 base URL.
- `DefaultHTTPTimeout` = `30 * time.Second`: DefaultHTTPTimeout is the default timeout for HTTP requests.
- `DefaultKeyPrefix` = `"workflow"`: DefaultKeyPrefix is the default key prefix used by KVStateStore.

### Variáveis e Erros

- `ErrInvalidID`: ErrInvalidID is returned when an execution report ID is empty or blank.
- `ErrMissingAPIToken`: ErrMissingAPIToken is returned when APIToken is empty.
- `ErrMissingAccountID`: ErrMissingAccountID is returned when AccountID is empty.
- `ErrMissingEventType`: ErrMissingEventType is returned when eventType is empty.
- `ErrMissingInstanceID`: ErrMissingInstanceID is returned when instanceID is empty.
- `ErrMissingNamespaceID`: ErrMissingNamespaceID is returned when NamespaceID is empty.
- `ErrMissingWorkflowName`: ErrMissingWorkflowName is returned when workflowName is empty.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Operation  string
	Code       int
	Message    string
	Body       string
}
```

APIError represents an error returned by the Cloudflare REST API.
Any occurrence of APIToken is automatically redacted.

**Campos:**

- `StatusCode` (`int`)
- `Operation` (`string`)
- `Code` (`int`)
- `Message` (`string`)
- `Body` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type Instance` (struct)

```go
type Instance struct {
	ID        string          `json:"id"`
	Status    string          `json:"status,omitempty"`
	VersionID string          `json:"version_id,omitempty"`
	Params    json.RawMessage `json:"params,omitempty"`
	Output    json.RawMessage `json:"output,omitempty"`
	Error     string          `json:"error,omitempty"`
	Queued    *time.Time      `json:"queued,omitempty"`
	Start     *time.Time      `json:"start,omitempty"`
	End       *time.Time      `json:"end,omitempty"`
}
```

Instance represents a Cloudflare Workflows execution instance.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Status` (`string`) — tag ``json:"status,omitempty"``
- `VersionID` (`string`) — tag ``json:"version_id,omitempty"``
- `Params` (`json.RawMessage`) — tag ``json:"params,omitempty"``
- `Output` (`json.RawMessage`) — tag ``json:"output,omitempty"``
- `Error` (`string`) — tag ``json:"error,omitempty"``
- `Queued` (`*time.Time`) — tag ``json:"queued,omitempty"``
- `Start` (`*time.Time`) — tag ``json:"start,omitempty"``
- `End` (`*time.Time`) — tag ``json:"end,omitempty"``

#### `type KVConfig` (struct)

```go
type KVConfig struct {
	// AccountID is the Cloudflare account identifier.
	AccountID string
	// NamespaceID is the Workers KV namespace identifier.
	NamespaceID string
	// APIToken is the Cloudflare API token with Workers KV permissions.
	APIToken string
	// KeyPrefix optionally prefixes all stored execution keys (default: "workflow").
	KeyPrefix string
	// BaseURL optionally overrides DefaultBaseURL.
	BaseURL string
}
```

KVConfig holds the connection settings for Cloudflare Workers KV.

**Campos:**

- `AccountID` (`string`): AccountID is the Cloudflare account identifier.
- `NamespaceID` (`string`): NamespaceID is the Workers KV namespace identifier.
- `APIToken` (`string`): APIToken is the Cloudflare API token with Workers KV permissions.
- `KeyPrefix` (`string`): KeyPrefix optionally prefixes all stored execution keys (default: "workflow").
- `BaseURL` (`string`): BaseURL optionally overrides DefaultBaseURL.

#### `type KVStateStore` (struct)

```go
type KVStateStore struct {
	accountID   string
	namespaceID string
	apiToken    string
	keyPrefix   string
	baseURL     string
	httpClient  *http.Client
}
```

KVStateStore persists and retrieves workflow.ExecutionReport values in
Cloudflare Workers KV via the Cloudflare REST API.

**Construtores:**

```go
func NewStateStore(cfg KVConfig, opts ...Option) (*KVStateStore, error)
```

- **Parâmetros:** `cfg KVConfig`, `opts ...Option`
- **Retornos:** `*KVStateStore`, `error`

NewStateStore creates a new KVStateStore backed by Cloudflare Workers KV.

**Métodos:**

```go
func (s *KVStateStore) Get(ctx context.Context, id string) (workflow.ExecutionReport, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `workflow.ExecutionReport`, `error`

Get fetches and decodes the workflow.ExecutionReport for id from Cloudflare Workers KV.
Returns workflow.ErrNotFound when the key does not exist (HTTP 404).

```go
func (s *KVStateStore) Save(ctx context.Context, report workflow.ExecutionReport) error
```

- **Parâmetros:** `ctx context.Context`, `report workflow.ExecutionReport`
- **Retornos:** `error`

Save marshals report as JSON and stores it in Cloudflare Workers KV.

#### `type Option` (named)

```go
type Option func(*commonOptions)
```

Option customizes KVStateStore or WorkflowsClient behavior.

**Construtores:**

```go
func WithBaseURL(baseURL string) Option
```

- **Parâmetros:** `baseURL string`
- **Retornos:** `Option`

WithBaseURL overrides the Cloudflare API base URL (useful for tests or proxies).

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient sets a custom *http.Client for API calls.

```go
func WithKeyPrefix(prefix string) Option
```

- **Parâmetros:** `prefix string`
- **Retornos:** `Option`

WithKeyPrefix sets the KV key prefix used by KVStateStore.

#### `type WorkflowsClient` (struct)

```go
type WorkflowsClient struct {
	accountID  string
	apiToken   string
	baseURL    string
	httpClient *http.Client
}
```

WorkflowsClient triggers, queries, and sends events to Cloudflare Workflows instances.

**Construtores:**

```go
func NewClient(cfg WorkflowsConfig, opts ...Option) (*WorkflowsClient, error)
```

- **Parâmetros:** `cfg WorkflowsConfig`, `opts ...Option`
- **Retornos:** `*WorkflowsClient`, `error`

NewClient creates a new WorkflowsClient for the Cloudflare Workflows REST API.

**Métodos:**

```go
func (c *WorkflowsClient) CreateInstance(ctx context.Context, workflowName string, params any) (Instance, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowName string`, `params any`
- **Retornos:** `Instance`, `error`

CreateInstance triggers a new Cloudflare Workflow instance.
Endpoint: POST /accounts/{account_id}/workflows/{workflow_name}/instances

```go
func (c *WorkflowsClient) GetInstance(ctx context.Context, workflowName, instanceID string) (Instance, error)
```

- **Parâmetros:** `ctx context.Context`, `workflowName string`, `instanceID string`
- **Retornos:** `Instance`, `error`

GetInstance retrieves the status and details of a Cloudflare Workflow instance.
Endpoint: GET /accounts/{account_id}/workflows/{workflow_name}/instances/{instance_id}

```go
func (c *WorkflowsClient) SendEvent(ctx context.Context, workflowName, instanceID, eventType string, payload any) error
```

- **Parâmetros:** `ctx context.Context`, `workflowName string`, `instanceID string`, `eventType string`, `payload any`
- **Retornos:** `error`

SendEvent delivers an external event to a running Cloudflare Workflow instance.
Endpoint: POST /accounts/{account_id}/workflows/{workflow_name}/instances/{instance_id}/events/{event_type}

#### `type WorkflowsConfig` (struct)

```go
type WorkflowsConfig struct {
	// AccountID is the Cloudflare account identifier.
	AccountID string
	// APIToken is the Cloudflare API token with Workflows permissions.
	APIToken string
	// BaseURL optionally overrides DefaultBaseURL.
	BaseURL string
}
```

WorkflowsConfig holds the connection settings for the Cloudflare Workflows REST API.

**Campos:**

- `AccountID` (`string`): AccountID is the Cloudflare account identifier.
- `APIToken` (`string`): APIToken is the Cloudflare API token with Workflows permissions.
- `BaseURL` (`string`): BaseURL optionally overrides DefaultBaseURL.

