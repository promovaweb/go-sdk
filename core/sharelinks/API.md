# Referência Completa de API — `github.com/promovaweb/go-sdk/core/sharelinks`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 11 tipo(s), 16 função(ões), 25 método(s), 1 constante(s), 9 variável(is)

## Pacote `sharelinks`

```go
import "github.com/promovaweb/go-sdk/core/sharelinks"
```

Package sharelinks implementa links públicos assinados e controlados com
escopo, senha opcional, limite de visualizações, expiração, revogação e
auditoria de acessos para aplicações multi-tenant em Go.

Operações administrativas exigem um tenant válido no context.Context via
core/tenant (fail-closed). O token opaco é exibido apenas na criação e
persistido somente como hash SHA-256 hexadecimal. A resolução pública valida
revogação, expiração, senha (SHA-256 salted com crypto/subtle.ConstantTimeCompare)
e limite de visualizações, incrementa o contador atomicamente, registra um
AccessLog e emite o evento sharelinks.accessed no runtime/events.

### Constantes

- `EventAccessed` = `"sharelinks.accessed"`: EventAccessed é o nome do evento publicado no runtime/events quando um link é acessado.

### Variáveis e Erros

- `ErrExpired`: Erros sentinela do módulo core/sharelinks.
- `ErrInvalidInput`: Erros sentinela do módulo core/sharelinks.
- `ErrInvalidPassword`: Erros sentinela do módulo core/sharelinks.
- `ErrMaxViewsReached`: Erros sentinela do módulo core/sharelinks.
- `ErrNilDB`: Erros sentinela do módulo core/sharelinks.
- `ErrNotFound`: Erros sentinela do módulo core/sharelinks.
- `ErrPasswordRequired`: Erros sentinela do módulo core/sharelinks.
- `ErrRevoked`: Erros sentinela do módulo core/sharelinks.
- `ErrScopeMismatch`: Erros sentinela do módulo core/sharelinks.

### Funções

```go
func CloneMetadata(src map[string]string) map[string]string
```

- **Parâmetros:** `src map[string]string`
- **Retornos:** `map[string]string`

CloneMetadata devolve uma cópia defensiva do mapa de metadados.

```go
func CloneTime(t *time.Time) *time.Time
```

- **Parâmetros:** `t *time.Time`
- **Retornos:** `*time.Time`

CloneTime devolve uma cópia defensiva de um ponteiro de time.Time.

```go
func HashPassword(password string) (string, error)
```

- **Parâmetros:** `password string`
- **Retornos:** `string`, `error`

HashPassword gera um hash SHA-256 salted no formato "<salt_hex>:<hash_hex>".

```go
func HashToken(plainToken string) string
```

- **Parâmetros:** `plainToken string`
- **Retornos:** `string`

HashToken calcula o SHA-256 hexadecimal do token opaco.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embutido com as migrations SQL do
módulo core/sharelinks.

```go
func RequireShareLink(svc *Service, requiredScope Scope, tokenExtractor func(*http.Request) string) func(http.Handler) http.Handler
```

- **Parâmetros:** `svc *Service`, `requiredScope Scope`, `tokenExtractor func(*http.Request) string`
- **Retornos:** `func(http.Handler) http.Handler`

RequireShareLink é um middleware HTTP que extrai o token público, resolve o
link via Service, valida o escopo exigido e injeta o ShareLink no contexto.

```go
func VerifyPassword(password, storedHash string) bool
```

- **Parâmetros:** `password string`, `storedHash string`
- **Retornos:** `bool`

VerifyPassword valida a senha em tempo constante contra o hash salted.

```go
func VerifyTokenHash(plainToken, expectedHash string) bool
```

- **Parâmetros:** `plainToken string`, `expectedHash string`
- **Retornos:** `bool`

VerifyTokenHash compara um token em texto puro com um hash hexadecimal em tempo constante.

```go
func WithShareLink(ctx context.Context, link ShareLink) context.Context
```

- **Parâmetros:** `ctx context.Context`, `link ShareLink`
- **Retornos:** `context.Context`

WithShareLink injeta um ShareLink validado no context.Context.

### Tipos

#### `type AccessLog` (struct)

```go
type AccessLog struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	LinkID     string    `json:"link_id"`
	IP         string    `json:"ip,omitempty"`
	UserAgent  string    `json:"user_agent,omitempty"`
	Allowed    bool      `json:"allowed"`
	Reason     string    `json:"reason,omitempty"`
	AccessedAt time.Time `json:"accessed_at"`
}
```

AccessLog registra uma tentativa de acesso (permitida ou negada) a um ShareLink.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `LinkID` (`string`) — tag ``json:"link_id"``
- `IP` (`string`) — tag ``json:"ip,omitempty"``
- `UserAgent` (`string`) — tag ``json:"user_agent,omitempty"``
- `Allowed` (`bool`) — tag ``json:"allowed"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``
- `AccessedAt` (`time.Time`) — tag ``json:"accessed_at"``

#### `type CreateInput` (struct)

```go
type CreateInput struct {
	ResourceType string            `json:"resource_type"`
	ResourceID   string            `json:"resource_id"`
	Scope        Scope             `json:"scope"`
	Password     string            `json:"-"`
	MaxViews     int64             `json:"max_views"`
	ExpiresAt    *time.Time        `json:"expires_at,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}
```

CreateInput reúne os parâmetros para criação de um novo ShareLink.

**Campos:**

- `ResourceType` (`string`) — tag ``json:"resource_type"``
- `ResourceID` (`string`) — tag ``json:"resource_id"``
- `Scope` (`Scope`) — tag ``json:"scope"``
- `Password` (`string`) — tag ``json:"-"``
- `MaxViews` (`int64`) — tag ``json:"max_views"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]ShareLink
	logs  map[string][]AccessLog
}
```

MemoryStore é uma implementação em memória thread-safe de Store.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria um MemoryStore vazio pronto para uso.

**Métodos:**

```go
func (m *MemoryStore) AppendAccessLog(_ context.Context, log AccessLog) error
```

- **Parâmetros:** `_ context.Context`, `log AccessLog`
- **Retornos:** `error`

AppendAccessLog adiciona um registro de auditoria ao link.

```go
func (m *MemoryStore) Create(_ context.Context, link ShareLink) error
```

- **Parâmetros:** `_ context.Context`, `link ShareLink`
- **Retornos:** `error`

Create persiste um novo ShareLink em memória.

```go
func (m *MemoryStore) GetByID(_ context.Context, tenantID, id string) (ShareLink, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `ShareLink`, `error`

GetByID busca um link pelo ID dentro do tenant informado.

```go
func (m *MemoryStore) GetByTokenHash(_ context.Context, tokenHash string) (ShareLink, error)
```

- **Parâmetros:** `_ context.Context`, `tokenHash string`
- **Retornos:** `ShareLink`, `error`

GetByTokenHash localiza um link comparando hashes em tempo constante.

```go
func (m *MemoryStore) IncrementViewCount(_ context.Context, id string, maxViews int64) (ShareLink, error)
```

- **Parâmetros:** `_ context.Context`, `id string`, `maxViews int64`
- **Retornos:** `ShareLink`, `error`

IncrementViewCount incrementa atomicamente ViewCount respeitando maxViews (0 = ilimitado).

```go
func (m *MemoryStore) ListAccessLogs(_ context.Context, tenantID, linkID string) ([]AccessLog, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `linkID string`
- **Retornos:** `[]AccessLog`, `error`

ListAccessLogs retorna os logs de acesso de um link dentro do tenant.

```go
func (m *MemoryStore) ListByResource(_ context.Context, tenantID, resourceType, resourceID string) ([]ShareLink, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `resourceType string`, `resourceID string`
- **Retornos:** `[]ShareLink`, `error`

ListByResource lista os links de um recurso dentro do tenant ordenados por criação.

```go
func (m *MemoryStore) PruneExpired(_ context.Context, tenantID string, before time.Time) (int64, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `before time.Time`
- **Retornos:** `int64`, `error`

PruneExpired remove links expirados antes de `before` dentro do tenant (e seus logs).

```go
func (m *MemoryStore) Revoke(_ context.Context, tenantID, id string, revokedAt time.Time) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`, `revokedAt time.Time`
- **Retornos:** `error`

Revoke marca um link como revogado no tenant informado.

#### `type ResolveInput` (struct)

```go
type ResolveInput struct {
	Password  string `json:"-"`
	IP        string `json:"ip,omitempty"`
	UserAgent string `json:"user_agent,omitempty"`
}
```

ResolveInput reúne os metadados da tentativa de resolução pública do link.

**Campos:**

- `Password` (`string`) — tag ``json:"-"``
- `IP` (`string`) — tag ``json:"ip,omitempty"``
- `UserAgent` (`string`) — tag ``json:"user_agent,omitempty"``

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
func (s *SQLStore) AppendAccessLog(ctx context.Context, log AccessLog) error
```

- **Parâmetros:** `ctx context.Context`, `log AccessLog`
- **Retornos:** `error`

AppendAccessLog grava um registro em share_link_access_logs.

```go
func (s *SQLStore) Create(ctx context.Context, link ShareLink) error
```

- **Parâmetros:** `ctx context.Context`, `link ShareLink`
- **Retornos:** `error`

Create insere um novo registro em share_links.

```go
func (s *SQLStore) GetByID(ctx context.Context, tenantID, id string) (ShareLink, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `ShareLink`, `error`

GetByID busca um link pelo ID dentro do tenant informado.

```go
func (s *SQLStore) GetByTokenHash(ctx context.Context, tokenHash string) (ShareLink, error)
```

- **Parâmetros:** `ctx context.Context`, `tokenHash string`
- **Retornos:** `ShareLink`, `error`

GetByTokenHash busca um link pelo hash SHA-256 do token.

```go
func (s *SQLStore) IncrementViewCount(ctx context.Context, id string, maxViews int64) (ShareLink, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `maxViews int64`
- **Retornos:** `ShareLink`, `error`

IncrementViewCount incrementa view_count atomicamente respeitando max_views.

```go
func (s *SQLStore) ListAccessLogs(ctx context.Context, tenantID, linkID string) ([]AccessLog, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `linkID string`
- **Retornos:** `[]AccessLog`, `error`

ListAccessLogs retorna os logs de acesso de um link no tenant.

```go
func (s *SQLStore) ListByResource(ctx context.Context, tenantID, resourceType, resourceID string) ([]ShareLink, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `resourceType string`, `resourceID string`
- **Retornos:** `[]ShareLink`, `error`

ListByResource lista os links de um recurso no tenant.

```go
func (s *SQLStore) PruneExpired(ctx context.Context, tenantID string, before time.Time) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `before time.Time`
- **Retornos:** `int64`, `error`

PruneExpired remove links expirados antes de `before` no tenant.

```go
func (s *SQLStore) Revoke(ctx context.Context, tenantID, id string, revokedAt time.Time) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`, `revokedAt time.Time`
- **Retornos:** `error`

Revoke marca o link como revogado dentro do tenant.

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

WithPostgresPlaceholders troca placeholders posicionais de '?' para '$1, $2, ...'.

#### `type Scope` (named)

```go
type Scope string
```

Scope define o nível de permissão concedido por um ShareLink.

**Métodos:**

```go
func (s Scope) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o escopo pertence ao conjunto suportado.

#### `type Service` (struct)

```go
type Service struct {
	store Store
	bus   *events.Bus
	now   func() time.Time
}
```

Service orquestra criação, resolução pública, revogação e auditoria de links.

**Construtores:**

```go
func NewService(store Store, opts ...ServiceOption) *Service
```

- **Parâmetros:** `store Store`, `opts ...ServiceOption`
- **Retornos:** `*Service`

NewService cria um Service sobre a implementação Store informada.

**Métodos:**

```go
func (s *Service) Create(ctx context.Context, in CreateInput) (ShareLink, string, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateInput`
- **Retornos:** `ShareLink`, `string`, `error`

Create gera um novo ShareLink no tenant atual e devolve o token opaco em texto puro
apenas nesta chamada. O token não é persistido.

```go
func (s *Service) ListAccessLogs(ctx context.Context, linkID string) ([]AccessLog, error)
```

- **Parâmetros:** `ctx context.Context`, `linkID string`
- **Retornos:** `[]AccessLog`, `error`

ListAccessLogs lista os logs de acesso de um link no tenant atual.

```go
func (s *Service) ListByResource(ctx context.Context, resourceType, resourceID string) ([]ShareLink, error)
```

- **Parâmetros:** `ctx context.Context`, `resourceType string`, `resourceID string`
- **Retornos:** `[]ShareLink`, `error`

ListByResource lista os links criados para um recurso no tenant atual.

```go
func (s *Service) PruneExpired(ctx context.Context) (int64, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `int64`, `error`

PruneExpired remove links expirados do tenant atual.

```go
func (s *Service) Resolve(ctx context.Context, plainToken string, in ResolveInput) (ShareLink, error)
```

- **Parâmetros:** `ctx context.Context`, `plainToken string`, `in ResolveInput`
- **Retornos:** `ShareLink`, `error`

Resolve valida um token opaco público (sem exigir tenant no contexto),
aplica revogação, expiração, senha opcional e limite MaxViews, incrementa
ViewCount atomicamente, grava AccessLog e emite sharelinks.accessed.

```go
func (s *Service) Revoke(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

Revoke revoga imediatamente um link pertencente ao tenant atual.

#### `type ServiceOption` (named)

```go
type ServiceOption func(*Service)
```

ServiceOption configura opções do Service.

**Construtores:**

```go
func WithClock(now func() time.Time) ServiceOption
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `ServiceOption`

WithClock permite injetar um relógio customizado em testes determinísticos.

```go
func WithEventBus(bus *events.Bus) ServiceOption
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `ServiceOption`

WithEventBus conecta um barramento runtime/events para emissão de sharelinks.accessed.

#### `type ShareLink` (struct)

```go
type ShareLink struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	TokenHash    string            `json:"token_hash"`
	ResourceType string            `json:"resource_type"`
	ResourceID   string            `json:"resource_id"`
	Scope        Scope             `json:"scope"`
	PasswordHash string            `json:"-"`
	MaxViews     int64             `json:"max_views"`
	ViewCount    int64             `json:"view_count"`
	ExpiresAt    *time.Time        `json:"expires_at,omitempty"`
	RevokedAt    *time.Time        `json:"revoked_at,omitempty"`
	CreatedBy    string            `json:"created_by,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
}
```

ShareLink representa um link público compartilhável com escopo e controles.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `TokenHash` (`string`) — tag ``json:"token_hash"``
- `ResourceType` (`string`) — tag ``json:"resource_type"``
- `ResourceID` (`string`) — tag ``json:"resource_id"``
- `Scope` (`Scope`) — tag ``json:"scope"``
- `PasswordHash` (`string`) — tag ``json:"-"``
- `MaxViews` (`int64`) — tag ``json:"max_views"``
- `ViewCount` (`int64`) — tag ``json:"view_count"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `RevokedAt` (`*time.Time`) — tag ``json:"revoked_at,omitempty"``
- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Construtores:**

```go
func ShareLinkFromContext(ctx context.Context) (ShareLink, bool)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `ShareLink`, `bool`

ShareLinkFromContext extrai o ShareLink validado do context.Context.

#### `type Store` (interface)

```go
type Store interface {
	Create(ctx context.Context, link ShareLink) error
	GetByID(ctx context.Context, tenantID, id string) (ShareLink, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (ShareLink, error)
	IncrementViewCount(ctx context.Context, id string, maxViews int64) (ShareLink, error)
	Revoke(ctx context.Context, tenantID, id string, revokedAt time.Time) error
	ListByResource(ctx context.Context, tenantID, resourceType, resourceID string) ([]ShareLink, error)
	AppendAccessLog(ctx context.Context, log AccessLog) error
	ListAccessLogs(ctx context.Context, tenantID, linkID string) ([]AccessLog, error)
	PruneExpired(ctx context.Context, tenantID string, before time.Time) (int64, error)
}
```

Store define o contrato de persistência para ShareLink e AccessLog.

**Métodos da interface:**

- `Create` (`func(ctx context.Context, link ShareLink) error`)
- `GetByID` (`func(ctx context.Context, tenantID, id string) (ShareLink, error)`)
- `GetByTokenHash` (`func(ctx context.Context, tokenHash string) (ShareLink, error)`)
- `IncrementViewCount` (`func(ctx context.Context, id string, maxViews int64) (ShareLink, error)`)
- `Revoke` (`func(ctx context.Context, tenantID, id string, revokedAt time.Time) error`)
- `ListByResource` (`func(ctx context.Context, tenantID, resourceType, resourceID string) ([]ShareLink, error)`)
- `AppendAccessLog` (`func(ctx context.Context, log AccessLog) error`)
- `ListAccessLogs` (`func(ctx context.Context, tenantID, linkID string) ([]AccessLog, error)`)
- `PruneExpired` (`func(ctx context.Context, tenantID string, before time.Time) (int64, error)`)

