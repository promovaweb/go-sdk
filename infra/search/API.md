# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/search`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 17 tipo(s), 19 função(ões), 22 método(s), 5 constante(s), 3 variável(is)

## Pacote `search`

```go
import "github.com/promovaweb/go-sdk/infra/search"
```

Package search provides unified, multi-tenant, fail-closed full-text search
with PT-BR Unicode normalization, BM25 field-weighted ranking, prefix
autocomplete, fuzzy typo tolerance, XSS-safe HTML highlighting, entity
facets, role/ACL access filtering, portable database/sql indexing, and
real-time auto-indexing via runtime/events.

### Constantes

- `DefaultSearchLimit` = `20`: DefaultSearchLimit is used when Query.Limit is zero or negative.
- `VisibilityInternal` = `"internal"`: Visibility defines standard document visibility levels.
- `VisibilityPrivate` = `"private"`: Visibility defines standard document visibility levels.
- `VisibilityPublic` = `"public"`: Visibility defines standard document visibility levels.
- `VisibilityRestricted` = `"restricted"`: Visibility defines standard document visibility levels.

### Variáveis e Erros

- `ErrInvalidDocument`: ErrInvalidDocument indicates that a document failed validation (missing tenant, entity, title/body, etc.).
- `ErrNilDB`: ErrNilDB indicates that a nil *sql.DB handle was supplied to NewSQLIndex.
- `ErrNotFound`: ErrNotFound indicates that the requested document does not exist in the tenant's index.

### Funções

```go
func HighlightSnippet(body string, queryTokens []string, fuzzy bool, maxRunes int) string
```

- **Parâmetros:** `body string`, `queryTokens []string`, `fuzzy bool`, `maxRunes int`
- **Retornos:** `string`

HighlightSnippet extracts a relevant excerpt around the first matched query
token in body, escapes all HTML, and wraps matches in <mark>...</mark>.

```go
func HighlightText(text string, queryTokens []string, fuzzy bool) string
```

- **Parâmetros:** `text string`, `queryTokens []string`, `fuzzy bool`
- **Retornos:** `string`

HighlightText safely escapes all raw HTML in text via html.EscapeString and wraps
tokens matching queryTokens in <mark>...</mark>, preventing XSS injection.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns the embedded SQL migration filesystem for the search module.

```go
func NormalizeText(s string) string
```

- **Parâmetros:** `s string`
- **Retornos:** `string`

NormalizeText lowercases and strips PT-BR/Latin accents while collapsing
non-alphanumeric separators into single spaces.

```go
func Tokenize(s string) []string
```

- **Parâmetros:** `s string`
- **Retornos:** `[]string`

Tokenize splits text into normalized PT-BR lowercase accent-free tokens.

### Tipos

#### `type AccessFilter` (named)

```go
type AccessFilter func(ctx context.Context, actor *identity.Actor, doc Document) bool
```

AccessFilter evaluates custom fine-grained authorization rules (e.g., core/authz)
before a candidate document is included in search hits or facet counts.

#### `type Document` (struct)

```go
type Document struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	EntityType   string            `json:"entity_type"`
	EntityID     string            `json:"entity_id"`
	Title        string            `json:"title"`
	Body         string            `json:"body,omitempty"`
	Tags         []string          `json:"tags,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	AllowedRoles []string          `json:"allowed_roles,omitempty"`
	Visibility   string            `json:"visibility,omitempty"`
	UpdatedAt    time.Time         `json:"updated_at"`
}
```

Document represents a polymorphic searchable record belonging to a tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `EntityType` (`string`) — tag ``json:"entity_type"``
- `EntityID` (`string`) — tag ``json:"entity_id"``
- `Title` (`string`) — tag ``json:"title"``
- `Body` (`string`) — tag ``json:"body,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `AllowedRoles` (`[]string`) — tag ``json:"allowed_roles,omitempty"``
- `Visibility` (`string`) — tag ``json:"visibility,omitempty"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (d Document) Clone() Document
```

- **Retornos:** `Document`

Clone returns a deep copy of Document safe against external slice/map mutation.

#### `type EventAction` (struct)

```go
type EventAction struct {
	Operation  EventOperation
	Document   Document
	ID         string
	EntityType string
	EntityID   string
}
```

EventAction is returned by an EventMapperFunc to instruct EventIndexer how
to synchronize a domain event with the search index.

**Campos:**

- `Operation` (`EventOperation`)
- `Document` (`Document`)
- `ID` (`string`)
- `EntityType` (`string`)
- `EntityID` (`string`)

**Construtores:**

```go
func DeleteEntityAction(entityType, entityID string) EventAction
```

- **Parâmetros:** `entityType string`, `entityID string`
- **Retornos:** `EventAction`

DeleteEntityAction builds an EventAction that removes (entityType, entityID) from the index.

```go
func DeleteIDAction(id string) EventAction
```

- **Parâmetros:** `id string`
- **Retornos:** `EventAction`

DeleteIDAction builds an EventAction that removes a specific document ID from the index.

```go
func IgnoreAction() EventAction
```

- **Retornos:** `EventAction`

IgnoreAction builds an EventAction that leaves the search index untouched.

```go
func UpsertAction(doc Document) EventAction
```

- **Parâmetros:** `doc Document`
- **Retornos:** `EventAction`

UpsertAction builds an EventAction that indexes or updates doc.

#### `type EventIndexer` (struct)

```go
type EventIndexer struct {
	service    *Service
	onError    func(ev events.Event, err error)
	bufferSize int

	mu      sync.RWMutex
	mappers []mapperEntry
	subs    []*events.Subscription
	wg      sync.WaitGroup
}
```

EventIndexer synchronizes domain events from runtime/events.Bus into a search Service.

**Construtores:**

```go
func NewEventIndexer(service *Service, opts ...EventIndexerOption) *EventIndexer
```

- **Parâmetros:** `service *Service`, `opts ...EventIndexerOption`
- **Retornos:** `*EventIndexer`

NewEventIndexer constructs an EventIndexer writing to service.

**Métodos:**

```go
func (ei *EventIndexer) Attach(bus *events.Bus, tenantIDs ...string) error
```

- **Parâmetros:** `bus *events.Bus`, `tenantIDs ...string`
- **Retornos:** `error`

Attach subscribes the EventIndexer to bus for one or more tenant IDs.
Because runtime/events.Bus is fail-closed and strictly partitioned per tenant,
pass every tenant ID whose events should be auto-indexed in background goroutines
(or call AttachTenant dynamically when onboarding new tenants).

```go
func (ei *EventIndexer) AttachTenant(ctx context.Context, bus *events.Bus) error
```

- **Parâmetros:** `ctx context.Context`, `bus *events.Bus`
- **Retornos:** `error`

AttachTenant subscribes to wildcard "*" on bus for the tenant present in ctx
and processes all matching registered topic mappers asynchronously.

```go
func (ei *EventIndexer) Close()
```

Close unsubscribes all active Bus subscriptions and waits for in-flight
background event handlers to finish.

```go
func (ei *EventIndexer) HandleEvent(ctx context.Context, ev events.Event) error
```

- **Parâmetros:** `ctx context.Context`, `ev events.Event`
- **Retornos:** `error`

HandleEvent processes a single events.Event synchronously under the event's TenantID.
This can be called directly in tests, custom hooks, or outbox consumers, and is
invoked automatically for active Bus subscriptions created via Attach / AttachTenant.

```go
func (ei *EventIndexer) RegisterEventMapper(topic string, mapper EventMapperFunc)
```

- **Parâmetros:** `topic string`, `mapper EventMapperFunc`

RegisterEventMapper registers an EventMapperFunc for a topic or wildcard pattern
(such as "crm.deal.created", "tickets.ticket.*", or "trash.item.deleted").

#### `type EventIndexerOption` (named)

```go
type EventIndexerOption func(*EventIndexer)
```

EventIndexerOption configures an EventIndexer.

**Construtores:**

```go
func WithEventBufferSize(size int) EventIndexerOption
```

- **Parâmetros:** `size int`
- **Retornos:** `EventIndexerOption`

WithEventBufferSize sets the per-tenant subscription channel capacity used by AttachTenant.

```go
func WithEventErrorHandler(fn func(ev events.Event, err error)) EventIndexerOption
```

- **Parâmetros:** `fn func(ev events.Event, err error)`
- **Retornos:** `EventIndexerOption`

WithEventErrorHandler registers a callback invoked whenever mapping or indexing an event fails.

#### `type EventMapperFunc` (named)

```go
type EventMapperFunc func(ctx context.Context, ev events.Event) (EventAction, error)
```

EventMapperFunc translates a runtime/events.Event into an EventAction.

#### `type EventOperation` (named)

```go
type EventOperation string
```

EventOperation describes whether a mapped domain event should upsert or delete
an entry in the search index.

#### `type Hit` (struct)

```go
type Hit struct {
	Document         Document `json:"document"`
	Score            float64  `json:"score"`
	TitleHighlight   string   `json:"title_highlight,omitempty"`
	SnippetHighlight string   `json:"snippet_highlight,omitempty"`
}
```

Hit represents a single ranked match returned by a search query.

**Campos:**

- `Document` (`Document`) — tag ``json:"document"``
- `Score` (`float64`) — tag ``json:"score"``
- `TitleHighlight` (`string`) — tag ``json:"title_highlight,omitempty"``
- `SnippetHighlight` (`string`) — tag ``json:"snippet_highlight,omitempty"``

#### `type Index` (interface)

```go
type Index interface {
	// Upsert inserts or updates a document in the index.
	Upsert(ctx context.Context, doc Document) error
	// Delete removes a document by tenantID and document ID.
	Delete(ctx context.Context, tenantID, id string) error
	// DeleteByEntity removes any document matching (tenantID, entityType, entityID).
	DeleteByEntity(ctx context.Context, tenantID, entityType, entityID string) error
	// Search executes a full-text query scoped strictly to tenantID.
	Search(ctx context.Context, tenantID string, query Query) (SearchResult, error)
}
```

Index defines the storage and retrieval contract for a multi-tenant search engine.

**Métodos da interface:**

- `Upsert` (`func(ctx context.Context, doc Document) error`): Upsert inserts or updates a document in the index.
- `Delete` (`func(ctx context.Context, tenantID, id string) error`): Delete removes a document by tenantID and document ID.
- `DeleteByEntity` (`func(ctx context.Context, tenantID, entityType, entityID string) error`): DeleteByEntity removes any document matching (tenantID, entityType, entityID).
- `Search` (`func(ctx context.Context, tenantID string, query Query) (SearchResult, error)`): Search executes a full-text query scoped strictly to tenantID.

#### `type MemoryIndex` (struct)

```go
type MemoryIndex struct {
	mu      sync.RWMutex
	tenants map[string]map[string]indexedDoc
}
```

MemoryIndex is a thread-safe, pure-stdlib in-memory BM25 full-text search index
partitioned strictly by TenantID.

**Construtores:**

```go
func NewMemoryIndex() *MemoryIndex
```

- **Retornos:** `*MemoryIndex`

NewMemoryIndex creates a ready-to-use thread-safe in-memory search index.

**Métodos:**

```go
func (m *MemoryIndex) Delete(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete removes a document by tenantID and document ID.

```go
func (m *MemoryIndex) DeleteByEntity(_ context.Context, tenantID, entityType, entityID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `entityType string`, `entityID string`
- **Retornos:** `error`

DeleteByEntity removes any document matching (tenantID, entityType, entityID).
It is idempotent when no document exists for that entity.

```go
func (m *MemoryIndex) Search(ctx context.Context, tenantID string, query Query) (SearchResult, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `query Query`
- **Retornos:** `SearchResult`, `error`

Search executes a tenant-scoped BM25 query with PT-BR normalization, prefix
autocomplete, optional Levenshtein<=1 fuzzy matching, XSS-safe highlighting,
entity-type facets, and role/ACL filtering.

```go
func (m *MemoryIndex) Upsert(_ context.Context, doc Document) error
```

- **Parâmetros:** `_ context.Context`, `doc Document`
- **Retornos:** `error`

Upsert inserts or replaces a document within its tenant partition.
If another document already exists for the same (TenantID, EntityType, EntityID)
under a different ID, it is replaced cleanly to prevent duplicate entity entries.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service.

**Construtores:**

```go
func WithAccessFilter(fn AccessFilter) Option
```

- **Parâmetros:** `fn AccessFilter`
- **Retornos:** `Option`

WithAccessFilter configures a fine-grained authorization filter evaluated
on every candidate document before returning hits or computing facets.

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used to stamp Document.UpdatedAt when omitted.

#### `type Query` (struct)

```go
type Query struct {
	Text        string   `json:"text"`
	EntityTypes []string `json:"entity_types,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	ActorRoles  []string `json:"actor_roles,omitempty"`
	Limit       int      `json:"limit,omitempty"`
	Offset      int      `json:"offset,omitempty"`
	Highlight   bool     `json:"highlight,omitempty"`
	Fuzzy       bool     `json:"fuzzy,omitempty"`

	// actor and accessFilter are populated internally by Service when evaluating per-hit ACLs.
	actor        *identity.Actor
	accessFilter AccessFilter
}
```

Query configures a full-text search operation within a tenant.

**Campos:**

- `Text` (`string`) — tag ``json:"text"``
- `EntityTypes` (`[]string`) — tag ``json:"entity_types,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `ActorRoles` (`[]string`) — tag ``json:"actor_roles,omitempty"``
- `Limit` (`int`) — tag ``json:"limit,omitempty"``
- `Offset` (`int`) — tag ``json:"offset,omitempty"``
- `Highlight` (`bool`) — tag ``json:"highlight,omitempty"``
- `Fuzzy` (`bool`) — tag ``json:"fuzzy,omitempty"``

#### `type SQLDialect` (named)

```go
type SQLDialect string
```

SQLDialect identifies the target SQL engine so SQLIndex can adapt placeholder
syntax and optional native full-text pre-filtering (PostgreSQL tsvector, SQLite FTS5, MySQL, D1).

#### `type SQLIndex` (struct)

```go
type SQLIndex struct {
	db       *sql.DB
	postgres bool
	dialect  SQLDialect
}
```

SQLIndex persists searchable documents in any *sql.DB engine without CGO,
combining SQL tenant/type pre-filtering with exact PT-BR BM25 scoring,
prefix/fuzzy matching, XSS-safe highlighting, and ACL filtering.

**Construtores:**

```go
func NewSQLIndex(db *sql.DB, opts ...SQLOption) (*SQLIndex, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLIndex`, `error`

NewSQLIndex creates a portable SQL-backed search index over db.

**Métodos:**

```go
func (s *SQLIndex) Delete(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete removes a document by tenantID and document ID.

```go
func (s *SQLIndex) DeleteByEntity(ctx context.Context, tenantID, entityType, entityID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `entityID string`
- **Retornos:** `error`

DeleteByEntity removes any document matching (tenantID, entityType, entityID).

```go
func (s *SQLIndex) Dialect() SQLDialect
```

- **Retornos:** `SQLDialect`

Dialect returns the configured SQLDialect.

```go
func (s *SQLIndex) Search(ctx context.Context, tenantID string, query Query) (SearchResult, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `query Query`
- **Retornos:** `SearchResult`, `error`

Search loads candidate documents for tenantID from search_documents and
evaluates full BM25 PT-BR ranking, prefix/fuzzy matching, facets, ACLs, and
XSS-safe highlighting.

```go
func (s *SQLIndex) Upsert(ctx context.Context, doc Document) error
```

- **Parâmetros:** `ctx context.Context`, `doc Document`
- **Retornos:** `error`

Upsert inserts or updates a document inside search_documents.
To stay 100% portable across PostgreSQL, SQLite, MySQL, and D1 without
dialect-specific UPSERT conflicts, it removes any prior record for the same
ID or (entity_type, entity_id) inside the tenant before inserting.

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLIndex)
```

SQLOption configures a SQLIndex.

**Construtores:**

```go
func WithDialect(dialect SQLDialect) SQLOption
```

- **Parâmetros:** `dialect SQLDialect`
- **Retornos:** `SQLOption`

WithDialect configures the SQL engine dialect. Selecting DialectPostgres
automatically enables $1, $2, ... numbered placeholders.

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders switches SQL query placeholders from ? to $1, $2, ...

#### `type SearchResult` (struct)

```go
type SearchResult struct {
	Hits   []Hit          `json:"hits"`
	Total  int            `json:"total"`
	Facets map[string]int `json:"facets"`
}
```

SearchResult aggregates paginated search hits, total matching count, and entity-type facets.

**Campos:**

- `Hits` (`[]Hit`) — tag ``json:"hits"``
- `Total` (`int`) — tag ``json:"total"``
- `Facets` (`map[string]int`) — tag ``json:"facets"``

#### `type Service` (struct)

```go
type Service struct {
	index        Index
	accessFilter AccessFilter
	clock        func() time.Time
}
```

Service provides fail-closed multi-tenant search and document indexing over an Index.

**Construtores:**

```go
func NewService(index Index, opts ...Option) *Service
```

- **Parâmetros:** `index Index`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a multi-tenant search Service backed by index.
When index is nil, a new MemoryIndex is used automatically.

**Métodos:**

```go
func (s *Service) Delete(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

Delete removes a document by ID within the tenant in ctx.

```go
func (s *Service) DeleteByEntity(ctx context.Context, entityType, entityID string) error
```

- **Parâmetros:** `ctx context.Context`, `entityType string`, `entityID string`
- **Retornos:** `error`

DeleteByEntity removes any document matching (entityType, entityID) within the tenant in ctx.

```go
func (s *Service) Index() Index
```

- **Retornos:** `Index`

Index returns the underlying Index implementation.

```go
func (s *Service) IndexBatch(ctx context.Context, docs []Document) error
```

- **Parâmetros:** `ctx context.Context`, `docs []Document`
- **Retornos:** `error`

IndexBatch upserts multiple documents within the current tenant in ctx.

```go
func (s *Service) IndexDocument(ctx context.Context, doc Document) (Document, error)
```

- **Parâmetros:** `ctx context.Context`, `doc Document`
- **Retornos:** `Document`, `error`

IndexDocument upserts a single document scoped strictly to the tenant in ctx.
If doc.TenantID is already set to a different tenant, ErrInvalidDocument is returned.

```go
func (s *Service) Search(ctx context.Context, query Query) (SearchResult, error)
```

- **Parâmetros:** `ctx context.Context`, `query Query`
- **Retornos:** `SearchResult`, `error`

Search executes a fail-closed multi-tenant full-text query, automatically
propagating the authenticated identity.Actor roles and any configured AccessFilter.

```go
func (s *Service) Upsert(ctx context.Context, doc Document) error
```

- **Parâmetros:** `ctx context.Context`, `doc Document`
- **Retornos:** `error`

Upsert is an alias for IndexDocument returning only error for convenience.

