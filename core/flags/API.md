# Referência Completa de API — `github.com/promovaweb/go-sdk/core/flags`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 16 tipo(s), 9 função(ões), 21 método(s), 1 constante(s), 3 variável(is)

## Pacote `flags`

```go
import "github.com/promovaweb/go-sdk/core/flags"
```

Package flags implementa feature flags, rollouts progressivos e segmentação
multi-tenant fail-closed para aplicações Go.

O módulo é construído sobre core/tenant (isolamento obrigatório por tenant),
core/identity (rastreamento opcional do ator em eventos de atualização) e
runtime/events (publicação de flags.updated para invalidação de cache e
broadcast em tempo real).

A avaliação é sempre explicável e fail-closed:

 1. Se a flag não existir no tenant, retorna Enabled: false e Reason: ReasonNotFound.
 2. Se Enabled == false (kill switch global), retorna Enabled: false e Reason: ReasonKillSwitch.
 3. Se houver override explícito para o TenantID, aplica o override (Reason: ReasonTenantOverride).
 4. Se EntitlementFeature estiver configurada e houver EntitlementChecker, exige aprovação (Reason: ReasonBillingEntitlement).
 5. Avalia TargetingRules ordenadas por Priority crescente (Reason: ReasonRuleMatch).
 6. Se RolloutPercent estiver em 0..100, aplica bucketing determinístico por SHA-256 de flagKey + ":" + subjectID (Reason: ReasonRollout).
 7. Caso contrário, retorna DefaultValue (Reason: ReasonDefault).

### Constantes

- `EventFlagsUpdated` = `"flags.updated"`: EventFlagsUpdated é o tópico publicado no runtime/events sempre que uma flag

### Variáveis e Erros

- `ErrInvalidFlag`: ErrInvalidFlag indica que a definição da flag é inválida.
- `ErrNilDB`: ErrNilDB indica que um *sql.DB nulo foi fornecido para NewSQLStore.
- `ErrNotFound`: ErrNotFound indica que a flag solicitada não foi encontrada no tenant.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embutido contendo as migrations SQL
da tabela feature_flags.

```go
func RequireFlag(
	svc *Service,
	flagKey string,
	extractor func(*http.Request) EvalContext,
	statusCode int,
) func(http.Handler) http.Handler
```

- **Parâmetros:** `svc *Service`, `flagKey string`, `extractor func(*http.Request) EvalContext`, `statusCode int`
- **Retornos:** `func(http.Handler) http.Handler`

RequireFlag retorna um middleware HTTP que bloqueia a requisição com statusCode
(403 por padrão se statusCode <= 0) quando a flag estiver desativada para o
EvalContext extraído da requisição.

```go
func RolloutBucket(flagKey, subjectID string) int
```

- **Parâmetros:** `flagKey string`, `subjectID string`
- **Retornos:** `int`

RolloutBucket calcula um bucket determinístico no intervalo [0, 99]
usando SHA-256 de flagKey + ":" + subjectID.

### Tipos

#### `type Condition` (struct)

```go
type Condition struct {
	Attribute string   `json:"attribute"`
	Operator  Operator `json:"operator"`
	Value     string   `json:"value,omitempty"`
	Values    []string `json:"values,omitempty"`
}
```

Condition representa uma condição individual de uma regra de segmentação.

**Campos:**

- `Attribute` (`string`) — tag ``json:"attribute"``
- `Operator` (`Operator`) — tag ``json:"operator"``
- `Value` (`string`) — tag ``json:"value,omitempty"``
- `Values` (`[]string`) — tag ``json:"values,omitempty"``

#### `type EntitlementChecker` (named)

```go
type EntitlementChecker func(ctx context.Context, feature string, evalCtx EvalContext) (bool, error)
```

EntitlementChecker é a função opcional que integra core/flags com
modules/billing para validar se o sujeito/tenant possui direito à feature.

#### `type EvalContext` (struct)

```go
type EvalContext struct {
	SubjectID   string            `json:"subject_id,omitempty"`
	UserID      string            `json:"user_id,omitempty"`
	AccountID   string            `json:"account_id,omitempty"`
	Plan        string            `json:"plan,omitempty"`
	Role        string            `json:"role,omitempty"`
	Environment string            `json:"environment,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}
```

EvalContext carrega os atributos do sujeito usados na avaliação da flag.

**Campos:**

- `SubjectID` (`string`) — tag ``json:"subject_id,omitempty"``
- `UserID` (`string`) — tag ``json:"user_id,omitempty"``
- `AccountID` (`string`) — tag ``json:"account_id,omitempty"``
- `Plan` (`string`) — tag ``json:"plan,omitempty"``
- `Role` (`string`) — tag ``json:"role,omitempty"``
- `Environment` (`string`) — tag ``json:"environment,omitempty"``
- `Attributes` (`map[string]string`) — tag ``json:"attributes,omitempty"``

#### `type EvalReason` (named)

```go
type EvalReason string
```

EvalReason explica por que uma flag foi avaliada para um determinado valor.

#### `type EvalResult` (struct)

```go
type EvalResult struct {
	Key     string     `json:"key"`
	Value   any        `json:"value"`
	Enabled bool       `json:"enabled"`
	Reason  EvalReason `json:"reason"`
	RuleID  string     `json:"rule_id,omitempty"`
}
```

EvalResult contém o resultado explicável da avaliação de uma flag.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `Value` (`any`) — tag ``json:"value"``
- `Enabled` (`bool`) — tag ``json:"enabled"``
- `Reason` (`EvalReason`) — tag ``json:"reason"``
- `RuleID` (`string`) — tag ``json:"rule_id,omitempty"``

**Métodos:**

```go
func (r EvalResult) String() string
```

- **Retornos:** `string`

String retorna uma representação resumida de EvalResult.

#### `type Flag` (struct)

```go
type Flag struct {
	ID                 string          `json:"id"`
	TenantID           string          `json:"tenant_id"`
	Key                string          `json:"key"`
	Name               string          `json:"name"`
	Description        string          `json:"description,omitempty"`
	Kind               FlagKind        `json:"kind"`
	Enabled            bool            `json:"enabled"`
	DefaultValue       any             `json:"default_value"`
	RolloutPercent     int             `json:"rollout_percent"`
	EntitlementFeature string          `json:"entitlement_feature,omitempty"`
	Rules              []TargetingRule `json:"rules,omitempty"`
	TenantOverrides    map[string]any  `json:"tenant_overrides,omitempty"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}
```

Flag define uma feature flag multi-tenant com kill switch, overrides,
regras de segmentação e rollout percentual determinístico.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Key` (`string`) — tag ``json:"key"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Kind` (`FlagKind`) — tag ``json:"kind"``
- `Enabled` (`bool`) — tag ``json:"enabled"``
- `DefaultValue` (`any`) — tag ``json:"default_value"``
- `RolloutPercent` (`int`) — tag ``json:"rollout_percent"``
- `EntitlementFeature` (`string`) — tag ``json:"entitlement_feature,omitempty"``
- `Rules` (`[]TargetingRule`) — tag ``json:"rules,omitempty"``
- `TenantOverrides` (`map[string]any`) — tag ``json:"tenant_overrides,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (f Flag) Validate() error
```

- **Retornos:** `error`

Validate valida os campos obrigatórios e limites da flag.

#### `type FlagKind` (named)

```go
type FlagKind string
```

FlagKind define o tipo de valor retornado por uma feature flag.

**Métodos:**

```go
func (k FlagKind) Valid() bool
```

- **Retornos:** `bool`

Valid verifica se o FlagKind é um dos valores suportados.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu    sync.RWMutex
	flags map[string]map[string]Flag // tenantID -> key -> Flag
}
```

MemoryStore é uma implementação thread-safe em memória de Store,
ideal para testes offline e protótipos.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria um MemoryStore vazio.

**Métodos:**

```go
func (m *MemoryStore) DeleteFlag(_ context.Context, tenantID, key string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `key string`
- **Retornos:** `error`

```go
func (m *MemoryStore) GetFlag(_ context.Context, tenantID, key string) (Flag, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `key string`
- **Retornos:** `Flag`, `error`

```go
func (m *MemoryStore) ListFlags(_ context.Context, tenantID string) ([]Flag, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Flag`, `error`

```go
func (m *MemoryStore) UpsertFlag(_ context.Context, flag Flag) error
```

- **Parâmetros:** `_ context.Context`, `flag Flag`
- **Retornos:** `error`

#### `type Operator` (named)

```go
type Operator string
```

Operator define os operadores de comparação usados em condições de segmentação.

**Métodos:**

```go
func (o Operator) Valid() bool
```

- **Retornos:** `bool`

Valid verifica se o Operator é um dos valores suportados.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implementa Store sobre *sql.DB (zero CGO), suportando SQLite,
MySQL e PostgreSQL via placeholders configuráveis.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore cria um SQLStore a partir de uma conexão *sql.DB existente.

**Métodos:**

```go
func (s *SQLStore) DeleteFlag(ctx context.Context, tenantID, key string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `key string`
- **Retornos:** `error`

```go
func (s *SQLStore) GetFlag(ctx context.Context, tenantID, key string) (Flag, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `key string`
- **Retornos:** `Flag`, `error`

```go
func (s *SQLStore) ListFlags(ctx context.Context, tenantID string) ([]Flag, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Flag`, `error`

```go
func (s *SQLStore) UpsertFlag(ctx context.Context, flag Flag) error
```

- **Parâmetros:** `ctx context.Context`, `flag Flag`
- **Retornos:** `error`

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLStore)
```

SQLStoreOption configura o comportamento do SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLStoreOption
```

- **Retornos:** `SQLStoreOption`

WithPostgresPlaceholders troca placeholders posicionais de '?' para '$1, $2, ...'
e utiliza sintaxe ON CONFLICT compatível com PostgreSQL.

#### `type Service` (struct)

```go
type Service struct {
	store       Store
	entitlement EntitlementChecker
	bus         *events.Bus
}
```

Service gerencia e avalia feature flags com isolamento multi-tenant fail-closed.

**Construtores:**

```go
func NewService(store Store, opts ...ServiceOption) *Service
```

- **Parâmetros:** `store Store`, `opts ...ServiceOption`
- **Retornos:** `*Service`

NewService cria um Service sobre o Store informado.

**Métodos:**

```go
func (s *Service) DeleteFlag(ctx context.Context, key string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `error`

DeleteFlag remove uma flag do tenant do contexto e publica flags.updated.

```go
func (s *Service) Evaluate(ctx context.Context, key string, evalCtx EvalContext) (EvalResult, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `evalCtx EvalContext`
- **Retornos:** `EvalResult`, `error`

Evaluate avalia uma flag de forma explicável e fail-closed.

```go
func (s *Service) EvaluateAll(ctx context.Context, evalCtx EvalContext) (map[string]EvalResult, error)
```

- **Parâmetros:** `ctx context.Context`, `evalCtx EvalContext`
- **Retornos:** `map[string]EvalResult`, `error`

EvaluateAll avalia todas as flags do tenant atual e retorna um mapa pronto
para hidratar o front-end (React, Inertia, Vue, Astro).

```go
func (s *Service) GetFlag(ctx context.Context, key string) (Flag, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `Flag`, `error`

GetFlag busca uma flag pelo seu Key no tenant do contexto.

```go
func (s *Service) IntValue(ctx context.Context, key string, evalCtx EvalContext, fallback int64) int64
```

- **Parâmetros:** `ctx context.Context`, `key string`, `evalCtx EvalContext`, `fallback int64`
- **Retornos:** `int64`

IntValue retorna o valor int64 da flag ou fallback se não encontrada/incompatível.

```go
func (s *Service) IsEnabled(ctx context.Context, key string, evalCtx EvalContext) bool
```

- **Parâmetros:** `ctx context.Context`, `key string`, `evalCtx EvalContext`
- **Retornos:** `bool`

IsEnabled é um atalho booleano fail-closed sobre Evaluate.

```go
func (s *Service) ListFlags(ctx context.Context) ([]Flag, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Flag`, `error`

ListFlags lista todas as flags do tenant do contexto.

```go
func (s *Service) StringValue(ctx context.Context, key string, evalCtx EvalContext, fallback string) string
```

- **Parâmetros:** `ctx context.Context`, `key string`, `evalCtx EvalContext`, `fallback string`
- **Retornos:** `string`

StringValue retorna o valor string da flag ou fallback se não encontrada/incompatível.

```go
func (s *Service) UpsertFlag(ctx context.Context, flag Flag) error
```

- **Parâmetros:** `ctx context.Context`, `flag Flag`
- **Retornos:** `error`

UpsertFlag cria ou atualiza uma flag no tenant do contexto e publica flags.updated.

#### `type ServiceOption` (named)

```go
type ServiceOption func(*Service)
```

ServiceOption configura opções opcionais do Service.

**Construtores:**

```go
func WithEntitlementChecker(checker EntitlementChecker) ServiceOption
```

- **Parâmetros:** `checker EntitlementChecker`
- **Retornos:** `ServiceOption`

WithEntitlementChecker configura a verificação opcional de entitlement de plano.

```go
func WithEventBus(bus *events.Bus) ServiceOption
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `ServiceOption`

WithEventBus configura o barramento runtime/events para publicar flags.updated.

#### `type Store` (interface)

```go
type Store interface {
	UpsertFlag(ctx context.Context, flag Flag) error
	GetFlag(ctx context.Context, tenantID, key string) (Flag, error)
	ListFlags(ctx context.Context, tenantID string) ([]Flag, error)
	DeleteFlag(ctx context.Context, tenantID, key string) error
}
```

Store define o contrato de persistência multi-tenant para feature flags.

**Métodos da interface:**

- `UpsertFlag` (`func(ctx context.Context, flag Flag) error`)
- `GetFlag` (`func(ctx context.Context, tenantID, key string) (Flag, error)`)
- `ListFlags` (`func(ctx context.Context, tenantID string) ([]Flag, error)`)
- `DeleteFlag` (`func(ctx context.Context, tenantID, key string) error`)

#### `type TargetingRule` (struct)

```go
type TargetingRule struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Priority   int         `json:"priority"`
	Conditions []Condition `json:"conditions"`
	ServeValue any         `json:"serve_value"`
	Enabled    bool        `json:"enabled"`
}
```

TargetingRule representa uma regra de segmentação ordenada por Priority crescente.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Name` (`string`) — tag ``json:"name"``
- `Priority` (`int`) — tag ``json:"priority"``
- `Conditions` (`[]Condition`) — tag ``json:"conditions"``
- `ServeValue` (`any`) — tag ``json:"serve_value"``
- `Enabled` (`bool`) — tag ``json:"enabled"``

#### `type UpdatedEvent` (struct)

```go
type UpdatedEvent struct {
	TenantID string `json:"tenant_id"`
	FlagKey  string `json:"flag_key"`
	Action   string `json:"action"` // "upsert" ou "delete"
	ActorID  string `json:"actor_id,omitempty"`
}
```

UpdatedEvent é o payload publicado no evento flags.updated.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `FlagKey` (`string`) — tag ``json:"flag_key"``
- `Action` (`string`) — tag ``json:"action"``: "upsert" ou "delete"
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``

