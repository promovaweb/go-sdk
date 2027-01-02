# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/knowledge`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 29 tipo(s), 13 função(ões), 51 método(s), 6 constante(s), 7 variável(is)

## Pacote `knowledge`

```go
import "github.com/promovaweb/go-sdk/modules/knowledge"
```

Package knowledge fornece uma base de conhecimento multi-tenant fail-closed
sobre Gemini File Search (ai/filesearch/gemini) ou backends plugáveis, com
controle de visibilidade e permissões, deduplicação por SHA-256, versionamento
de documentos, citações de fundamentação, log de consumo e feedback de consultas.

### Constantes

- `TopicBaseCreated` = `"knowledge.base.created"`
- `TopicBaseDeleted` = `"knowledge.base.deleted"`
- `TopicDocumentDeleted` = `"knowledge.document.deleted"`
- `TopicDocumentIndexed` = `"knowledge.document.indexed"`
- `TopicQueryExecuted` = `"knowledge.query.executed"`
- `TopicQueryRated` = `"knowledge.query.rated"`

### Variáveis e Erros

- `ErrAccessDenied`: ErrAccessDenied indica que o ator não possui permissão para acessar a base solicitada.
- `ErrBaseInactive`: ErrBaseInactive indica tentativa de operação em uma base inativa.
- `ErrInvalidInput`: ErrInvalidInput indica parâmetros inválidos ou ausentes.
- `ErrNilBackend`: ErrNilBackend indica que um SearchBackend nulo foi passado ao construtor de Service.
- `ErrNilDB`: ErrNilDB indica que um *sql.DB nulo foi passado ao construtor de SQLStore.
- `ErrNoAccessibleBases`: ErrNoAccessibleBases indica que não há bases ativas acessíveis para a consulta.
- `ErrNotFound`: ErrNotFound indica que o recurso solicitado não existe no namespace do tenant.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o filesystem embarcado com as migrações SQL do módulo knowledge,
compatível com infra/db.Migrator.

### Tipos

#### `type AccessCheckerFunc` (named)

```go
type AccessCheckerFunc func(ctx context.Context, actor identity.Actor, base KnowledgeBase) error
```

AccessCheckerFunc permite plugar uma política customizada de autorização por base.
Retornar erro nega o acesso à base.

#### `type BackendQueryRequest` (struct)

```go
type BackendQueryRequest struct {
	ExternalStoreIDs []string
	Question         string
	TopK             int
}
```

BackendQueryRequest define os parâmetros de consulta enviados ao SearchBackend.

**Campos:**

- `ExternalStoreIDs` (`[]string`)
- `Question` (`string`)
- `TopK` (`int`)

#### `type BackendQueryResponse` (struct)

```go
type BackendQueryResponse struct {
	Answer         string
	Citations      []Citation
	TokensUsed     int64
	CostMicroCents int64
}
```

BackendQueryResponse contém a resposta e citações retornadas pelo SearchBackend.

**Campos:**

- `Answer` (`string`)
- `Citations` (`[]Citation`)
- `TokensUsed` (`int64`)
- `CostMicroCents` (`int64`)

#### `type BaseFilter` (struct)

```go
type BaseFilter struct {
	Visibility Visibility
	AccountID  string
	ActiveOnly bool
	Limit      int
	Offset     int
}
```

BaseFilter filtra a listagem de bases de conhecimento.

**Campos:**

- `Visibility` (`Visibility`)
- `AccountID` (`string`)
- `ActiveOnly` (`bool`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type Citation` (struct)

```go
type Citation struct {
	DocumentID string  `json:"document_id,omitempty"`
	Title      string  `json:"title,omitempty"`
	Snippet    string  `json:"snippet,omitempty"`
	Score      float64 `json:"score,omitempty"`
}
```

Citation representa um trecho de fundamentação retornado por uma consulta RAG.

**Campos:**

- `DocumentID` (`string`) — tag ``json:"document_id,omitempty"``
- `Title` (`string`) — tag ``json:"title,omitempty"``
- `Snippet` (`string`) — tag ``json:"snippet,omitempty"``
- `Score` (`float64`) — tag ``json:"score,omitempty"``

#### `type CreateBaseInput` (struct)

```go
type CreateBaseInput struct {
	ID           string     `json:"id,omitempty"`
	Name         string     `json:"name"`
	Description  string     `json:"description,omitempty"`
	Visibility   Visibility `json:"visibility,omitempty"`
	AccountID    string     `json:"account_id,omitempty"`
	AllowedRoles []string   `json:"allowed_roles,omitempty"`
}
```

CreateBaseInput define os parâmetros para criação de uma KnowledgeBase.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Visibility` (`Visibility`) — tag ``json:"visibility,omitempty"``
- `AccountID` (`string`) — tag ``json:"account_id,omitempty"``
- `AllowedRoles` (`[]string`) — tag ``json:"allowed_roles,omitempty"``

#### `type Document` (struct)

```go
type Document struct {
	ID            string            `json:"id"`
	TenantID      string            `json:"tenant_id"`
	BaseID        string            `json:"base_id"`
	ExternalDocID string            `json:"external_doc_id"`
	Title         string            `json:"title"`
	Filename      string            `json:"filename"`
	MIMEType      string            `json:"mime_type"`
	SHA256        string            `json:"sha256"`
	ByteSize      int64             `json:"byte_size"`
	Version       int               `json:"version"`
	Status        DocumentStatus    `json:"status"`
	Tags          []string          `json:"tags,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	UploadedBy    string            `json:"uploaded_by,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}
```

Document representa um documento enviado e indexado em uma KnowledgeBase.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `BaseID` (`string`) — tag ``json:"base_id"``
- `ExternalDocID` (`string`) — tag ``json:"external_doc_id"``
- `Title` (`string`) — tag ``json:"title"``
- `Filename` (`string`) — tag ``json:"filename"``
- `MIMEType` (`string`) — tag ``json:"mime_type"``
- `SHA256` (`string`) — tag ``json:"sha256"``
- `ByteSize` (`int64`) — tag ``json:"byte_size"``
- `Version` (`int`) — tag ``json:"version"``
- `Status` (`DocumentStatus`) — tag ``json:"status"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `UploadedBy` (`string`) — tag ``json:"uploaded_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (d Document) Clone() Document
```

- **Retornos:** `Document`

Clone retorna uma cópia profunda segura para uso concorrente.

#### `type DocumentFilter` (struct)

```go
type DocumentFilter struct {
	Status DocumentStatus
	Tag    string
	Limit  int
	Offset int
}
```

DocumentFilter filtra a listagem de documentos de uma base.

**Campos:**

- `Status` (`DocumentStatus`)
- `Tag` (`string`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type DocumentStatus` (named)

```go
type DocumentStatus string
```

DocumentStatus indica o estado de indexação de um documento.

#### `type GeminiBackend` (struct)

```go
type GeminiBackend struct {
	client *gemini.Client
	model  string
}
```

GeminiBackend implementa SearchBackend delegando diretamente para *gemini.Client
(ai/filesearch/gemini).

**Construtores:**

```go
func NewGeminiBackend(client *gemini.Client, opts ...GeminiBackendOption) (*GeminiBackend, error)
```

- **Parâmetros:** `client *gemini.Client`, `opts ...GeminiBackendOption`
- **Retornos:** `*GeminiBackend`, `error`

NewGeminiBackend cria um SearchBackend sobre *gemini.Client.

**Métodos:**

```go
func (b *GeminiBackend) CreateRemoteStore(ctx context.Context, displayName string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `displayName string`
- **Retornos:** `string`, `error`

CreateRemoteStore cria um File Search Store na Gemini API.

```go
func (b *GeminiBackend) DeleteDocument(ctx context.Context, externalDocID string) error
```

- **Parâmetros:** `ctx context.Context`, `externalDocID string`
- **Retornos:** `error`

DeleteDocument remove o documento do Gemini File Search e do seu MetadataStore.

```go
func (b *GeminiBackend) DeleteRemoteStore(ctx context.Context, externalStoreID string) error
```

- **Parâmetros:** `ctx context.Context`, `externalStoreID string`
- **Retornos:** `error`

DeleteRemoteStore remove um File Search Store na Gemini API (force=true).

```go
func (b *GeminiBackend) IndexDocument(ctx context.Context, req IndexDocumentRequest) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `req IndexDocumentRequest`
- **Retornos:** `string`, `error`

IndexDocument envia o conteúdo ao Gemini File Search Store e retorna o identificador do documento.

```go
func (b *GeminiBackend) Query(ctx context.Context, req BackendQueryRequest) (BackendQueryResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req BackendQueryRequest`
- **Retornos:** `BackendQueryResponse`, `error`

Query executa generateContent com file_search nos stores informados e converte citações e tokens.

#### `type GeminiBackendOption` (named)

```go
type GeminiBackendOption func(*GeminiBackend)
```

GeminiBackendOption configura opções do GeminiBackend.

**Construtores:**

```go
func WithGeminiModel(model string) GeminiBackendOption
```

- **Parâmetros:** `model string`
- **Retornos:** `GeminiBackendOption`

WithGeminiModel sobrescreve o modelo utilizado nas consultas do GeminiBackend.

#### `type IndexDocumentRequest` (struct)

```go
type IndexDocumentRequest struct {
	DocumentID      string
	ExternalStoreID string
	Title           string
	Filename        string
	MIMEType        string
	Data            []byte
	Metadata        map[string]string
}
```

IndexDocumentRequest representa o envio de um documento ao SearchBackend.

**Campos:**

- `DocumentID` (`string`)
- `ExternalStoreID` (`string`)
- `Title` (`string`)
- `Filename` (`string`)
- `MIMEType` (`string`)
- `Data` (`[]byte`)
- `Metadata` (`map[string]string`)

#### `type KnowledgeBase` (struct)

```go
type KnowledgeBase struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	Name            string     `json:"name"`
	Description     string     `json:"description,omitempty"`
	Visibility      Visibility `json:"visibility"`
	AccountID       string     `json:"account_id,omitempty"`
	AllowedRoles    []string   `json:"allowed_roles,omitempty"`
	ExternalStoreID string     `json:"external_store_id"`
	DocumentCount   int        `json:"document_count"`
	Active          bool       `json:"active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
```

KnowledgeBase representa uma coleção isolada de documentos indexados para RAG.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Visibility` (`Visibility`) — tag ``json:"visibility"``
- `AccountID` (`string`) — tag ``json:"account_id,omitempty"``
- `AllowedRoles` (`[]string`) — tag ``json:"allowed_roles,omitempty"``
- `ExternalStoreID` (`string`) — tag ``json:"external_store_id"``
- `DocumentCount` (`int`) — tag ``json:"document_count"``
- `Active` (`bool`) — tag ``json:"active"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (b KnowledgeBase) Clone() KnowledgeBase
```

- **Retornos:** `KnowledgeBase`

Clone retorna uma cópia profunda segura para uso concorrente.

#### `type MemoryBackend` (struct)

```go
type MemoryBackend struct {
	mu     sync.RWMutex
	seq    atomic.Uint64
	stores map[string]map[string]string           // tenantID -> storeID -> displayName
	docs   map[string]map[string]memoryIndexedDoc // tenantID -> externalDocID -> doc
}
```

MemoryBackend implementa SearchBackend em memória de forma thread-safe para testes 100% offline.

**Construtores:**

```go
func NewMemoryBackend() *MemoryBackend
```

- **Retornos:** `*MemoryBackend`

NewMemoryBackend cria um SearchBackend em memória.

**Métodos:**

```go
func (m *MemoryBackend) CreateRemoteStore(ctx context.Context, displayName string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `displayName string`
- **Retornos:** `string`, `error`

CreateRemoteStore cria um store remoto simulado no namespace do tenant.

```go
func (m *MemoryBackend) DeleteDocument(ctx context.Context, externalDocID string) error
```

- **Parâmetros:** `ctx context.Context`, `externalDocID string`
- **Retornos:** `error`

DeleteDocument remove o documento indexado do MemoryBackend.

```go
func (m *MemoryBackend) DeleteRemoteStore(ctx context.Context, externalStoreID string) error
```

- **Parâmetros:** `ctx context.Context`, `externalStoreID string`
- **Retornos:** `error`

DeleteRemoteStore remove o store simulado e seus documentos indexados no tenant.

```go
func (m *MemoryBackend) IndexDocument(ctx context.Context, req IndexDocumentRequest) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `req IndexDocumentRequest`
- **Retornos:** `string`, `error`

IndexDocument armazena o conteúdo do documento em memória para busca offline.

```go
func (m *MemoryBackend) Query(ctx context.Context, req BackendQueryRequest) (BackendQueryResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req BackendQueryRequest`
- **Retornos:** `BackendQueryResponse`, `error`

Query realiza busca por relevância lexical nos documentos dos stores informados.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu    sync.RWMutex
	bases map[string]map[string]KnowledgeBase // tenantID -> baseID -> KnowledgeBase
	docs  map[string]map[string]Document      // tenantID -> docID -> Document
	logs  map[string]map[string]QueryLog      // tenantID -> logID -> QueryLog
}
```

MemoryStore implementa Store em memória de forma thread-safe e fail-closed por tenant.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria um MemoryStore pronto para uso concorrente.

**Métodos:**

```go
func (s *MemoryStore) DeleteBase(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

```go
func (s *MemoryStore) DeleteDocument(ctx context.Context, baseID, docID string) error
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `docID string`
- **Retornos:** `error`

```go
func (s *MemoryStore) FindDocumentBySHA256(ctx context.Context, baseID, sha256Hex string) (Document, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `sha256Hex string`
- **Retornos:** `Document`, `bool`, `error`

```go
func (s *MemoryStore) GetBase(ctx context.Context, id string) (KnowledgeBase, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `KnowledgeBase`, `error`

```go
func (s *MemoryStore) GetDocument(ctx context.Context, baseID, docID string) (Document, error)
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `docID string`
- **Retornos:** `Document`, `error`

```go
func (s *MemoryStore) GetQueryLog(ctx context.Context, id string) (QueryLog, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `QueryLog`, `error`

```go
func (s *MemoryStore) ListBases(ctx context.Context, filter BaseFilter) ([]KnowledgeBase, error)
```

- **Parâmetros:** `ctx context.Context`, `filter BaseFilter`
- **Retornos:** `[]KnowledgeBase`, `error`

```go
func (s *MemoryStore) ListDocuments(ctx context.Context, baseID string, filter DocumentFilter) ([]Document, error)
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `filter DocumentFilter`
- **Retornos:** `[]Document`, `error`

```go
func (s *MemoryStore) ListQueryLogs(ctx context.Context, filter QueryLogFilter) ([]QueryLog, error)
```

- **Parâmetros:** `ctx context.Context`, `filter QueryLogFilter`
- **Retornos:** `[]QueryLog`, `error`

```go
func (s *MemoryStore) SaveBase(ctx context.Context, base KnowledgeBase) error
```

- **Parâmetros:** `ctx context.Context`, `base KnowledgeBase`
- **Retornos:** `error`

```go
func (s *MemoryStore) SaveDocument(ctx context.Context, doc Document) error
```

- **Parâmetros:** `ctx context.Context`, `doc Document`
- **Retornos:** `error`

```go
func (s *MemoryStore) SaveQueryLog(ctx context.Context, log QueryLog) error
```

- **Parâmetros:** `ctx context.Context`, `log QueryLog`
- **Retornos:** `error`

```go
func (s *MemoryStore) UpdateQueryLogHelpful(ctx context.Context, id string, helpful bool) error
```

- **Parâmetros:** `ctx context.Context`, `id string`, `helpful bool`
- **Retornos:** `error`

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configura dependências opcionais do Service.

**Construtores:**

```go
func WithAccessChecker(fn AccessCheckerFunc) Option
```

- **Parâmetros:** `fn AccessCheckerFunc`
- **Retornos:** `Option`

WithAccessChecker injeta uma política customizada de autorização por KnowledgeBase.

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock injeta uma função de relógio para timestamps determinísticos.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus injeta um *events.Bus para publicação de eventos de domínio.

```go
func WithIDGenerator(fn func(prefix string) string) Option
```

- **Parâmetros:** `fn func(prefix string) string`
- **Retornos:** `Option`

WithIDGenerator injeta um gerador de identificadores customizado.

```go
func WithUsageRecorder(fn UsageRecorderFunc) Option
```

- **Parâmetros:** `fn UsageRecorderFunc`
- **Retornos:** `Option`

WithUsageRecorder injeta um consumidor de logs de uso (ex.: modules/billing).

#### `type QueryLog` (struct)

```go
type QueryLog struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id"`
	BaseID         string     `json:"base_id"`
	ActorID        string     `json:"actor_id,omitempty"`
	AgentID        string     `json:"agent_id,omitempty"`
	Question       string     `json:"question"`
	Answer         string     `json:"answer"`
	Citations      []Citation `json:"citations,omitempty"`
	TokensUsed     int64      `json:"tokens_used"`
	LatencyMs      int64      `json:"latency_ms"`
	CostMicroCents int64      `json:"cost_micro_cents"`
	Helpful        *bool      `json:"helpful,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
```

QueryLog registra uma consulta executada, seu custo e feedback de utilidade.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `BaseID` (`string`) — tag ``json:"base_id"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `AgentID` (`string`) — tag ``json:"agent_id,omitempty"``
- `Question` (`string`) — tag ``json:"question"``
- `Answer` (`string`) — tag ``json:"answer"``
- `Citations` (`[]Citation`) — tag ``json:"citations,omitempty"``
- `TokensUsed` (`int64`) — tag ``json:"tokens_used"``
- `LatencyMs` (`int64`) — tag ``json:"latency_ms"``
- `CostMicroCents` (`int64`) — tag ``json:"cost_micro_cents"``
- `Helpful` (`*bool`) — tag ``json:"helpful,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (l QueryLog) Clone() QueryLog
```

- **Retornos:** `QueryLog`

Clone retorna uma cópia profunda segura para uso concorrente.

#### `type QueryLogFilter` (struct)

```go
type QueryLogFilter struct {
	BaseID  string
	ActorID string
	AgentID string
	Since   time.Time
	Until   time.Time
	Limit   int
	Offset  int
}
```

QueryLogFilter filtra a listagem de logs de consulta.

**Campos:**

- `BaseID` (`string`)
- `ActorID` (`string`)
- `AgentID` (`string`)
- `Since` (`time.Time`)
- `Until` (`time.Time`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type QueryRequest` (struct)

```go
type QueryRequest struct {
	BaseIDs  []string `json:"base_ids,omitempty"`
	Question string   `json:"question"`
	AgentID  string   `json:"agent_id,omitempty"`
	TopK     int      `json:"top_k,omitempty"`
}
```

QueryRequest define os parâmetros de uma consulta sobre uma ou mais bases.

**Campos:**

- `BaseIDs` (`[]string`) — tag ``json:"base_ids,omitempty"``
- `Question` (`string`) — tag ``json:"question"``
- `AgentID` (`string`) — tag ``json:"agent_id,omitempty"``
- `TopK` (`int`) — tag ``json:"top_k,omitempty"``

#### `type QueryResult` (struct)

```go
type QueryResult struct {
	QueryLogID     string     `json:"query_log_id"`
	Answer         string     `json:"answer"`
	Citations      []Citation `json:"citations,omitempty"`
	TokensUsed     int64      `json:"tokens_used"`
	LatencyMs      int64      `json:"latency_ms"`
	CostMicroCents int64      `json:"cost_micro_cents"`
}
```

QueryResult contém a resposta sintetizada, citações e métricas de consumo.

**Campos:**

- `QueryLogID` (`string`) — tag ``json:"query_log_id"``
- `Answer` (`string`) — tag ``json:"answer"``
- `Citations` (`[]Citation`) — tag ``json:"citations,omitempty"``
- `TokensUsed` (`int64`) — tag ``json:"tokens_used"``
- `LatencyMs` (`int64`) — tag ``json:"latency_ms"``
- `CostMicroCents` (`int64`) — tag ``json:"cost_micro_cents"``

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configura o comportamento do SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders configura o SQLStore para reescrever placeholders ? em $1, $2, ...

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implementa Store sobre *sql.DB (zero CGO, compatível com SQLite e PostgreSQL).

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore cria um SQLStore respaldado por *sql.DB.

**Métodos:**

```go
func (s *SQLStore) DeleteBase(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

```go
func (s *SQLStore) DeleteDocument(ctx context.Context, baseID, docID string) error
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `docID string`
- **Retornos:** `error`

```go
func (s *SQLStore) FindDocumentBySHA256(ctx context.Context, baseID, sha256Hex string) (Document, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `sha256Hex string`
- **Retornos:** `Document`, `bool`, `error`

```go
func (s *SQLStore) GetBase(ctx context.Context, id string) (KnowledgeBase, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `KnowledgeBase`, `error`

```go
func (s *SQLStore) GetDocument(ctx context.Context, baseID, docID string) (Document, error)
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `docID string`
- **Retornos:** `Document`, `error`

```go
func (s *SQLStore) GetQueryLog(ctx context.Context, id string) (QueryLog, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `QueryLog`, `error`

```go
func (s *SQLStore) ListBases(ctx context.Context, filter BaseFilter) ([]KnowledgeBase, error)
```

- **Parâmetros:** `ctx context.Context`, `filter BaseFilter`
- **Retornos:** `[]KnowledgeBase`, `error`

```go
func (s *SQLStore) ListDocuments(ctx context.Context, baseID string, filter DocumentFilter) ([]Document, error)
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `filter DocumentFilter`
- **Retornos:** `[]Document`, `error`

```go
func (s *SQLStore) ListQueryLogs(ctx context.Context, filter QueryLogFilter) ([]QueryLog, error)
```

- **Parâmetros:** `ctx context.Context`, `filter QueryLogFilter`
- **Retornos:** `[]QueryLog`, `error`

```go
func (s *SQLStore) SaveBase(ctx context.Context, base KnowledgeBase) error
```

- **Parâmetros:** `ctx context.Context`, `base KnowledgeBase`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveDocument(ctx context.Context, doc Document) error
```

- **Parâmetros:** `ctx context.Context`, `doc Document`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveQueryLog(ctx context.Context, log QueryLog) error
```

- **Parâmetros:** `ctx context.Context`, `log QueryLog`
- **Retornos:** `error`

```go
func (s *SQLStore) UpdateQueryLogHelpful(ctx context.Context, id string, helpful bool) error
```

- **Parâmetros:** `ctx context.Context`, `id string`, `helpful bool`
- **Retornos:** `error`

#### `type SearchBackend` (interface)

```go
type SearchBackend interface {
	CreateRemoteStore(ctx context.Context, displayName string) (string, error)
	DeleteRemoteStore(ctx context.Context, externalStoreID string) error
	IndexDocument(ctx context.Context, req IndexDocumentRequest) (string, error)
	DeleteDocument(ctx context.Context, externalDocID string) error
	Query(ctx context.Context, req BackendQueryRequest) (BackendQueryResponse, error)
}
```

SearchBackend abstrai o motor de indexação e busca semântica (RAG).

**Métodos da interface:**

- `CreateRemoteStore` (`func(ctx context.Context, displayName string) (string, error)`)
- `DeleteRemoteStore` (`func(ctx context.Context, externalStoreID string) error`)
- `IndexDocument` (`func(ctx context.Context, req IndexDocumentRequest) (string, error)`)
- `DeleteDocument` (`func(ctx context.Context, externalDocID string) error`)
- `Query` (`func(ctx context.Context, req BackendQueryRequest) (BackendQueryResponse, error)`)

#### `type Service` (struct)

```go
type Service struct {
	store         Store
	backend       SearchBackend
	accessChecker AccessCheckerFunc
	usageRecorder UsageRecorderFunc
	bus           *events.Bus
	clock         func() time.Time
	idGen         func(prefix string) string
}
```

Service orquestra bases de conhecimento, documentos, controle de acesso, consultas RAG e telemetria.

**Construtores:**

```go
func NewService(store Store, backend SearchBackend, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `backend SearchBackend`, `opts ...Option`
- **Retornos:** `*Service`

NewService cria um Service pronto para uso concorrente.

**Métodos:**

```go
func (s *Service) CreateBase(ctx context.Context, input CreateBaseInput) (KnowledgeBase, error)
```

- **Parâmetros:** `ctx context.Context`, `input CreateBaseInput`
- **Retornos:** `KnowledgeBase`, `error`

CreateBase cria uma nova KnowledgeBase e inicializa seu store remoto no SearchBackend.

```go
func (s *Service) DeleteBase(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

DeleteBase remove a base localmente e exclui o store remoto no SearchBackend.

```go
func (s *Service) DeleteDocument(ctx context.Context, baseID, docID string) error
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `docID string`
- **Retornos:** `error`

DeleteDocument remove um documento do SearchBackend e do Store, atualizando DocumentCount.

```go
func (s *Service) GetBase(ctx context.Context, id string) (KnowledgeBase, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `KnowledgeBase`, `error`

GetBase retorna uma KnowledgeBase pelo ID dentro do tenant atual.

```go
func (s *Service) GetUsageStats(ctx context.Context, filter QueryLogFilter) (UsageStats, error)
```

- **Parâmetros:** `ctx context.Context`, `filter QueryLogFilter`
- **Retornos:** `UsageStats`, `error`

GetUsageStats agrega métricas de consumo e feedback das consultas do tenant.

```go
func (s *Service) ListBases(ctx context.Context, filter BaseFilter) ([]KnowledgeBase, error)
```

- **Parâmetros:** `ctx context.Context`, `filter BaseFilter`
- **Retornos:** `[]KnowledgeBase`, `error`

ListBases lista as bases do tenant aplicando filtros opcionais.

```go
func (s *Service) ListDocuments(ctx context.Context, baseID string, filter DocumentFilter) ([]Document, error)
```

- **Parâmetros:** `ctx context.Context`, `baseID string`, `filter DocumentFilter`
- **Retornos:** `[]Document`, `error`

ListDocuments lista documentos de uma base dentro do tenant atual.

```go
func (s *Service) ListQueryLogs(ctx context.Context, filter QueryLogFilter) ([]QueryLog, error)
```

- **Parâmetros:** `ctx context.Context`, `filter QueryLogFilter`
- **Retornos:** `[]QueryLog`, `error`

ListQueryLogs lista os logs de consulta do tenant atual.

```go
func (s *Service) Query(ctx context.Context, req QueryRequest) (QueryResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req QueryRequest`
- **Retornos:** `QueryResult`, `error`

Query verifica permissão de acesso em cada base, executa a busca no SearchBackend,
persiste QueryLog e invoca UsageRecorder (quando configurado).

```go
func (s *Service) RateQuery(ctx context.Context, queryLogID string, helpful bool) error
```

- **Parâmetros:** `ctx context.Context`, `queryLogID string`, `helpful bool`
- **Retornos:** `error`

RateQuery registra o feedback de utilidade (helpful) de uma consulta executada.

```go
func (s *Service) UploadDocument(ctx context.Context, input UploadDocumentInput) (Document, error)
```

- **Parâmetros:** `ctx context.Context`, `input UploadDocumentInput`
- **Retornos:** `Document`, `error`

UploadDocument calcula SHA-256 para deduplicação, incrementa Version para o mesmo filename,
indexa o arquivo no SearchBackend e atualiza a contagem da base.

#### `type Store` (interface)

```go
type Store interface {
	SaveBase(ctx context.Context, base KnowledgeBase) error
	GetBase(ctx context.Context, id string) (KnowledgeBase, error)
	ListBases(ctx context.Context, filter BaseFilter) ([]KnowledgeBase, error)
	DeleteBase(ctx context.Context, id string) error

	SaveDocument(ctx context.Context, doc Document) error
	GetDocument(ctx context.Context, baseID, docID string) (Document, error)
	FindDocumentBySHA256(ctx context.Context, baseID, sha256Hex string) (Document, bool, error)
	ListDocuments(ctx context.Context, baseID string, filter DocumentFilter) ([]Document, error)
	DeleteDocument(ctx context.Context, baseID, docID string) error

	SaveQueryLog(ctx context.Context, log QueryLog) error
	GetQueryLog(ctx context.Context, id string) (QueryLog, error)
	UpdateQueryLogHelpful(ctx context.Context, id string, helpful bool) error
	ListQueryLogs(ctx context.Context, filter QueryLogFilter) ([]QueryLog, error)
}
```

Store define a persistência multi-tenant para bases, documentos e logs de consulta.

**Métodos da interface:**

- `SaveBase` (`func(ctx context.Context, base KnowledgeBase) error`)
- `GetBase` (`func(ctx context.Context, id string) (KnowledgeBase, error)`)
- `ListBases` (`func(ctx context.Context, filter BaseFilter) ([]KnowledgeBase, error)`)
- `DeleteBase` (`func(ctx context.Context, id string) error`)
- `SaveDocument` (`func(ctx context.Context, doc Document) error`)
- `GetDocument` (`func(ctx context.Context, baseID, docID string) (Document, error)`)
- `FindDocumentBySHA256` (`func(ctx context.Context, baseID, sha256Hex string) (Document, bool, error)`)
- `ListDocuments` (`func(ctx context.Context, baseID string, filter DocumentFilter) ([]Document, error)`)
- `DeleteDocument` (`func(ctx context.Context, baseID, docID string) error`)
- `SaveQueryLog` (`func(ctx context.Context, log QueryLog) error`)
- `GetQueryLog` (`func(ctx context.Context, id string) (QueryLog, error)`)
- `UpdateQueryLogHelpful` (`func(ctx context.Context, id string, helpful bool) error`)
- `ListQueryLogs` (`func(ctx context.Context, filter QueryLogFilter) ([]QueryLog, error)`)

#### `type UploadDocumentInput` (struct)

```go
type UploadDocumentInput struct {
	ID       string            `json:"id,omitempty"`
	BaseID   string            `json:"base_id"`
	Title    string            `json:"title,omitempty"`
	Filename string            `json:"filename"`
	MIMEType string            `json:"mime_type,omitempty"`
	Content  io.Reader         `json:"-"`
	Data     []byte            `json:"-"`
	Tags     []string          `json:"tags,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}
```

UploadDocumentInput define os parâmetros para envio e indexação de um documento.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``
- `BaseID` (`string`) — tag ``json:"base_id"``
- `Title` (`string`) — tag ``json:"title,omitempty"``
- `Filename` (`string`) — tag ``json:"filename"``
- `MIMEType` (`string`) — tag ``json:"mime_type,omitempty"``
- `Content` (`io.Reader`) — tag ``json:"-"``
- `Data` (`[]byte`) — tag ``json:"-"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

#### `type UsageRecorderFunc` (named)

```go
type UsageRecorderFunc func(ctx context.Context, log QueryLog) error
```

UsageRecorderFunc permite plugar contabilização externa de consumo (ex.: modules/billing).

#### `type UsageStats` (struct)

```go
type UsageStats struct {
	TotalQueries        int64            `json:"total_queries"`
	TotalTokens         int64            `json:"total_tokens"`
	TotalCostMicroCents int64            `json:"total_cost_micro_cents"`
	AvgLatencyMs        int64            `json:"avg_latency_ms"`
	HelpfulCount        int64            `json:"helpful_count"`
	UnhelpfulCount      int64            `json:"unhelpful_count"`
	ByBase              map[string]int64 `json:"by_base,omitempty"`
	ByAgent             map[string]int64 `json:"by_agent,omitempty"`
}
```

UsageStats agrega métricas de consumo e qualidade das consultas do tenant.

**Campos:**

- `TotalQueries` (`int64`) — tag ``json:"total_queries"``
- `TotalTokens` (`int64`) — tag ``json:"total_tokens"``
- `TotalCostMicroCents` (`int64`) — tag ``json:"total_cost_micro_cents"``
- `AvgLatencyMs` (`int64`) — tag ``json:"avg_latency_ms"``
- `HelpfulCount` (`int64`) — tag ``json:"helpful_count"``
- `UnhelpfulCount` (`int64`) — tag ``json:"unhelpful_count"``
- `ByBase` (`map[string]int64`) — tag ``json:"by_base,omitempty"``
- `ByAgent` (`map[string]int64`) — tag ``json:"by_agent,omitempty"``

#### `type Visibility` (named)

```go
type Visibility string
```

Visibility define o nível de acesso exigido para consultar uma KnowledgeBase.

**Métodos:**

```go
func (v Visibility) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o valor de Visibility é suportado.

