# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/approvals`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 13 tipo(s), 11 função(ões), 29 método(s), 5 constante(s), 6 variável(is)

## Pacote `approvals`

```go
import "github.com/promovaweb/go-sdk/ai/approvals"
```

Package approvals implements a persistent, fail-closed multi-tenant
human-in-the-loop (HITL) approval inbox for AI agent tool executions.

It provides:
  - Configurable per-tenant/agent/tool policies (auto_approve, require_approval,
    deny) with wildcard matching such as "stripe_*", "asaas_create_*", and "*".
  - A durable approval request lifecycle (pending -> approved/rejected/expired
    -> executed/failed) with editable arguments before human approval.
  - Thread-safe MemoryStore, zero-CGO SQLStore (*sql.DB with ? and $1
    placeholder modes), and embedded SQL migrations via Migrations().
  - Real-time domain events published to runtime/events.
  - ApprovalGate helper ready to plug into ai/agents tool execution flows.

### Constantes

- `EventApproved` = `"ai.approval.approved"`: Domain event topics published to runtime/events.
- `EventExecuted` = `"ai.approval.executed"`: Domain event topics published to runtime/events.
- `EventExpired` = `"ai.approval.expired"`: Domain event topics published to runtime/events.
- `EventRejected` = `"ai.approval.rejected"`: Domain event topics published to runtime/events.
- `EventRequested` = `"ai.approval.requested"`: Domain event topics published to runtime/events.

### Variáveis e Erros

- `ErrDeniedByPolicy`: Sentinel errors returned by the approvals package.
- `ErrExpired`: Sentinel errors returned by the approvals package.
- `ErrInvalidInput`: Sentinel errors returned by the approvals package.
- `ErrInvalidTransition`: Sentinel errors returned by the approvals package.
- `ErrNilDB`: Sentinel errors returned by the approvals package.
- `ErrNotFound`: Sentinel errors returned by the approvals package.

### Funções

```go
func MatchToolPattern(pattern, toolName string) bool
```

- **Parâmetros:** `pattern string`, `toolName string`
- **Retornos:** `bool`

MatchToolPattern reports whether toolName matches pattern.
Supports exact matches, "*", and glob patterns such as "stripe_*" or "asaas_create_*".

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns the embedded filesystem containing the SQL migrations
for ai_approval_policies and ai_approval_requests.

### Tipos

#### `type ApprovalGate` (struct)

```go
type ApprovalGate struct {
	svc *Service
}
```

ApprovalGate is a helper designed to plug into ai/agents tool execution flows.
It evaluates tenant/agent/tool policies and either allows execution immediately,
denies execution with ErrDeniedByPolicy, or enqueues a pending ApprovalRequest.

**Construtores:**

```go
func NewApprovalGate(svc *Service) *ApprovalGate
```

- **Parâmetros:** `svc *Service`
- **Retornos:** `*ApprovalGate`

NewApprovalGate returns an ApprovalGate backed by svc.

**Métodos:**

```go
func (g *ApprovalGate) CheckOrRequest(
	ctx context.Context,
	agentID, sessionID, toolName, serverName, summary string,
	args json.RawMessage,
) (GateResult, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `sessionID string`, `toolName string`, `serverName string`, `summary string`, `args json.RawMessage`
- **Retornos:** `GateResult`, `error`

CheckOrRequest evaluates the policy for (agentID, toolName).
  - PolicyAutoApprove: returns GateResult{Allowed: true, Decision: PolicyAutoApprove, Effective: args}, nil.
  - PolicyDeny: returns GateResult{Allowed: false, Decision: PolicyDeny}, ErrDeniedByPolicy.
  - PolicyRequireApproval: creates a pending ApprovalRequest and returns
    GateResult{Allowed: false, Decision: PolicyRequireApproval, Pending: true, Request: &req}, nil.

#### `type ApprovalRequest` (struct)

```go
type ApprovalRequest struct {
	ID              string          `json:"id"`
	TenantID        string          `json:"tenant_id"`
	AgentID         string          `json:"agent_id"`
	SessionID       string          `json:"session_id,omitempty"`
	ToolName        string          `json:"tool_name"`
	ServerName      string          `json:"server_name,omitempty"`
	Summary         string          `json:"summary"`
	Arguments       json.RawMessage `json:"arguments,omitempty"`
	EditedArguments json.RawMessage `json:"edited_arguments,omitempty"`
	Status          ApprovalStatus  `json:"status"`
	RequestedBy     string          `json:"requested_by,omitempty"`
	DecidedBy       string          `json:"decided_by,omitempty"`
	DecisionNote    string          `json:"decision_note,omitempty"`
	ExecutionResult json.RawMessage `json:"execution_result,omitempty"`
	ExecutionError  string          `json:"execution_error,omitempty"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	DecidedAt       *time.Time      `json:"decided_at,omitempty"`
	ExecutedAt      *time.Time      `json:"executed_at,omitempty"`
}
```

ApprovalRequest represents a persisted human-in-the-loop approval request.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `AgentID` (`string`) — tag ``json:"agent_id"``
- `SessionID` (`string`) — tag ``json:"session_id,omitempty"``
- `ToolName` (`string`) — tag ``json:"tool_name"``
- `ServerName` (`string`) — tag ``json:"server_name,omitempty"``
- `Summary` (`string`) — tag ``json:"summary"``
- `Arguments` (`json.RawMessage`) — tag ``json:"arguments,omitempty"``
- `EditedArguments` (`json.RawMessage`) — tag ``json:"edited_arguments,omitempty"``
- `Status` (`ApprovalStatus`) — tag ``json:"status"``
- `RequestedBy` (`string`) — tag ``json:"requested_by,omitempty"``
- `DecidedBy` (`string`) — tag ``json:"decided_by,omitempty"``
- `DecisionNote` (`string`) — tag ``json:"decision_note,omitempty"``
- `ExecutionResult` (`json.RawMessage`) — tag ``json:"execution_result,omitempty"``
- `ExecutionError` (`string`) — tag ``json:"execution_error,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `DecidedAt` (`*time.Time`) — tag ``json:"decided_at,omitempty"``
- `ExecutedAt` (`*time.Time`) — tag ``json:"executed_at,omitempty"``

**Métodos:**

```go
func (r ApprovalRequest) EffectiveArguments() json.RawMessage
```

- **Retornos:** `json.RawMessage`

EffectiveArguments returns EditedArguments when present, otherwise Arguments.

#### `type ApprovalStatus` (named)

```go
type ApprovalStatus string
```

ApprovalStatus represents the lifecycle state of an ApprovalRequest.

**Métodos:**

```go
func (s ApprovalStatus) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether s is a recognized ApprovalStatus.

#### `type GateResult` (struct)

```go
type GateResult struct {
	Allowed   bool             `json:"allowed"`
	Decision  PolicyDecision   `json:"decision"`
	Pending   bool             `json:"pending"`
	Request   *ApprovalRequest `json:"request,omitempty"`
	Effective json.RawMessage  `json:"effective_arguments,omitempty"`
}
```

GateResult is returned by ApprovalGate.CheckOrRequest.

**Campos:**

- `Allowed` (`bool`) — tag ``json:"allowed"``
- `Decision` (`PolicyDecision`) — tag ``json:"decision"``
- `Pending` (`bool`) — tag ``json:"pending"``
- `Request` (`*ApprovalRequest`) — tag ``json:"request,omitempty"``
- `Effective` (`json.RawMessage`) — tag ``json:"effective_arguments,omitempty"``

#### `type ListFilter` (struct)

```go
type ListFilter struct {
	AgentID   string
	SessionID string
	ToolName  string
	Status    ApprovalStatus
	Limit     int
	Offset    int
}
```

ListFilter narrows approval request queries.

**Campos:**

- `AgentID` (`string`)
- `SessionID` (`string`)
- `ToolName` (`string`)
- `Status` (`ApprovalStatus`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu       sync.RWMutex
	policies map[string]map[string]ToolPolicy      // tenantID -> policyID -> ToolPolicy
	requests map[string]map[string]ApprovalRequest // tenantID -> requestID -> ApprovalRequest
}
```

MemoryStore is a thread-safe in-memory Store implementation.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore returns an empty thread-safe MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) CreateRequest(_ context.Context, r ApprovalRequest) (ApprovalRequest, error)
```

- **Parâmetros:** `_ context.Context`, `r ApprovalRequest`
- **Retornos:** `ApprovalRequest`, `error`

```go
func (m *MemoryStore) ExpireOverdue(_ context.Context, tenantID string, now time.Time) ([]ApprovalRequest, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `now time.Time`
- **Retornos:** `[]ApprovalRequest`, `error`

```go
func (m *MemoryStore) GetRequest(_ context.Context, tenantID, id string) (ApprovalRequest, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `ApprovalRequest`, `error`

```go
func (m *MemoryStore) ListPolicies(_ context.Context, tenantID, agentID string) ([]ToolPolicy, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `agentID string`
- **Retornos:** `[]ToolPolicy`, `error`

```go
func (m *MemoryStore) ListRequests(_ context.Context, tenantID string, filter ListFilter) ([]ApprovalRequest, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ListFilter`
- **Retornos:** `[]ApprovalRequest`, `error`

```go
func (m *MemoryStore) UpdateRequest(_ context.Context, r ApprovalRequest) (ApprovalRequest, error)
```

- **Parâmetros:** `_ context.Context`, `r ApprovalRequest`
- **Retornos:** `ApprovalRequest`, `error`

```go
func (m *MemoryStore) UpsertPolicy(_ context.Context, p ToolPolicy) (ToolPolicy, error)
```

- **Parâmetros:** `_ context.Context`, `p ToolPolicy`
- **Retornos:** `ToolPolicy`, `error`

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service created with NewService.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for timestamps and expiration checks.

```go
func WithDefaultPolicy(d PolicyDecision) Option
```

- **Parâmetros:** `d PolicyDecision`
- **Retornos:** `Option`

WithDefaultPolicy sets the fallback PolicyDecision when no ToolPolicy matches.

```go
func WithDefaultTTL(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithDefaultTTL sets the default expiration TTL for newly created ApprovalRequests.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches a runtime/events Bus to publish real-time approval lifecycle events.

#### `type PolicyDecision` (named)

```go
type PolicyDecision string
```

PolicyDecision defines how a tool invocation is handled by the gate.

**Métodos:**

```go
func (d PolicyDecision) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether d is a recognized PolicyDecision.

#### `type SQLOption` (named)

```go
type SQLOption func(*sqlStoreConfig)
```

SQLOption configures a SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders configures SQLStore to rewrite '?' placeholders
to PostgreSQL '$1', '$2', ... style.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore is a zero-CGO *sql.DB implementation of Store compatible with
SQLite/libSQL/Turso ('?') and PostgreSQL ('$1').

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore over db. Returns ErrNilDB if db is nil.

**Métodos:**

```go
func (s *SQLStore) CreateRequest(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `r ApprovalRequest`
- **Retornos:** `ApprovalRequest`, `error`

```go
func (s *SQLStore) ExpireOverdue(ctx context.Context, tenantID string, now time.Time) ([]ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `now time.Time`
- **Retornos:** `[]ApprovalRequest`, `error`

```go
func (s *SQLStore) GetRequest(ctx context.Context, tenantID, id string) (ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `ApprovalRequest`, `error`

```go
func (s *SQLStore) ListPolicies(ctx context.Context, tenantID, agentID string) ([]ToolPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `agentID string`
- **Retornos:** `[]ToolPolicy`, `error`

```go
func (s *SQLStore) ListRequests(ctx context.Context, tenantID string, filter ListFilter) ([]ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ListFilter`
- **Retornos:** `[]ApprovalRequest`, `error`

```go
func (s *SQLStore) UpdateRequest(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `r ApprovalRequest`
- **Retornos:** `ApprovalRequest`, `error`

```go
func (s *SQLStore) UpsertPolicy(ctx context.Context, p ToolPolicy) (ToolPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `p ToolPolicy`
- **Retornos:** `ToolPolicy`, `error`

#### `type Service` (struct)

```go
type Service struct {
	store         Store
	bus           *events.Bus
	clock         func() time.Time
	defaultTTL    time.Duration
	defaultPolicy PolicyDecision
}
```

Service implements fail-closed multi-tenant approval policy evaluation
and human-in-the-loop request lifecycle management.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService constructs a Service backed by store.

**Métodos:**

```go
func (s *Service) Approve(ctx context.Context, id, decidedBy string, editedArgs json.RawMessage, note string) (ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `decidedBy string`, `editedArgs json.RawMessage`, `note string`
- **Retornos:** `ApprovalRequest`, `error`

Approve transitions a pending request to approved, optionally recording editedArgs and a note.

```go
func (s *Service) EvaluatePolicy(ctx context.Context, agentID, toolName string) (PolicyDecision, *ToolPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `toolName string`
- **Retornos:** `PolicyDecision`, `*ToolPolicy`, `error`

EvaluatePolicy finds the most specific matching ToolPolicy for agentID and toolName.
Returns PolicyDecision and the matched policy (if any).

```go
func (s *Service) ExpireOverdue(ctx context.Context) (int64, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `int64`, `error`

ExpireOverdue transitions all overdue pending requests in the current tenant to expired.

```go
func (s *Service) Get(ctx context.Context, id string) (ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `ApprovalRequest`, `error`

Get returns a single ApprovalRequest by ID scoped to the current tenant.

```go
func (s *Service) List(ctx context.Context, filter ListFilter) ([]ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListFilter`
- **Retornos:** `[]ApprovalRequest`, `error`

List returns approval requests matching filter scoped to the current tenant.

```go
func (s *Service) ListPending(ctx context.Context, agentID string, limit int) ([]ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `limit int`
- **Retornos:** `[]ApprovalRequest`, `error`

ListPending returns all pending requests for the current tenant.

```go
func (s *Service) ListPolicies(ctx context.Context, agentID string) ([]ToolPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`
- **Retornos:** `[]ToolPolicy`, `error`

ListPolicies returns policies for the current tenant, optionally filtered by agentID.

```go
func (s *Service) MarkExecuted(ctx context.Context, id string, result json.RawMessage, execErr error) (ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `result json.RawMessage`, `execErr error`
- **Retornos:** `ApprovalRequest`, `error`

MarkExecuted records the outcome of executing an approved request.

```go
func (s *Service) Reject(ctx context.Context, id, decidedBy, reason string) (ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `decidedBy string`, `reason string`
- **Retornos:** `ApprovalRequest`, `error`

Reject transitions a pending request to rejected with a reason.

```go
func (s *Service) RequestApproval(ctx context.Context, req ApprovalRequest) (ApprovalRequest, error)
```

- **Parâmetros:** `ctx context.Context`, `req ApprovalRequest`
- **Retornos:** `ApprovalRequest`, `error`

RequestApproval creates a new pending ApprovalRequest in the current tenant.

```go
func (s *Service) SetPolicy(ctx context.Context, p ToolPolicy) (ToolPolicy, error)
```

- **Parâmetros:** `ctx context.Context`, `p ToolPolicy`
- **Retornos:** `ToolPolicy`, `error`

SetPolicy creates or updates a ToolPolicy for the current tenant.

#### `type Store` (interface)

```go
type Store interface {
	UpsertPolicy(ctx context.Context, p ToolPolicy) (ToolPolicy, error)
	ListPolicies(ctx context.Context, tenantID, agentID string) ([]ToolPolicy, error)

	CreateRequest(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error)
	GetRequest(ctx context.Context, tenantID, id string) (ApprovalRequest, error)
	UpdateRequest(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error)
	ListRequests(ctx context.Context, tenantID string, filter ListFilter) ([]ApprovalRequest, error)
	ExpireOverdue(ctx context.Context, tenantID string, now time.Time) ([]ApprovalRequest, error)
}
```

Store defines the persistence contract for approval policies and requests.
Every method must enforce tenantID scoping strictly.

**Métodos da interface:**

- `UpsertPolicy` (`func(ctx context.Context, p ToolPolicy) (ToolPolicy, error)`)
- `ListPolicies` (`func(ctx context.Context, tenantID, agentID string) ([]ToolPolicy, error)`)
- `CreateRequest` (`func(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error)`)
- `GetRequest` (`func(ctx context.Context, tenantID, id string) (ApprovalRequest, error)`)
- `UpdateRequest` (`func(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error)`)
- `ListRequests` (`func(ctx context.Context, tenantID string, filter ListFilter) ([]ApprovalRequest, error)`)
- `ExpireOverdue` (`func(ctx context.Context, tenantID string, now time.Time) ([]ApprovalRequest, error)`)

#### `type ToolPolicy` (struct)

```go
type ToolPolicy struct {
	ID           string         `json:"id"`
	TenantID     string         `json:"tenant_id"`
	AgentID      string         `json:"agent_id,omitempty"`
	ToolPattern  string         `json:"tool_pattern"`
	Decision     PolicyDecision `json:"decision"`
	ExpiresAfter time.Duration  `json:"expires_after,omitempty"`
	Description  string         `json:"description,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}
```

ToolPolicy configures the approval decision for a tenant/agent/tool pattern.
Wildcards such as "stripe_*", "asaas_create_*", and "*" are supported.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `AgentID` (`string`) — tag ``json:"agent_id,omitempty"``
- `ToolPattern` (`string`) — tag ``json:"tool_pattern"``
- `Decision` (`PolicyDecision`) — tag ``json:"decision"``
- `ExpiresAfter` (`time.Duration`) — tag ``json:"expires_after,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

