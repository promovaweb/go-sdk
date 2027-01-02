# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/memory`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 14 tipo(s), 9 função(ões), 35 método(s), 0 constante(s), 4 variável(is)

## Pacote `memory`

```go
import "github.com/promovaweb/go-sdk/ai/memory"
```

Package memory provides a fail-closed, multi-tenant three-layer memory
system for AI agents built on core/tenant, core/identity, and ai.

It supports:
  - Long-term memory scoped by Subject (user, contact, company, account, agent)
    with upsert by (Subject, Kind, Key), expiration, filtering, and LGPD
    ForgetSubject erasure.
  - Episodic correction memory (RecordCorrection) that formats actionable
    lessons into a prompt block (BuildContextPrompt) for ai/agents.
  - Pluggable automatic extraction (Extractor / LLMExtractor) powered by
    ai.StructuredOutput.
  - In-memory thread-safe storage (MemoryStore) and zero-CGO SQL storage
    (SQLStore) with embedded migrations via Migrations() fs.FS.

### Variáveis e Erros

- `ErrInvalidMemory`: ErrInvalidMemory indica que os dados do item de memoria ou correcao sao invalidos.
- `ErrInvalidSubject`: ErrInvalidSubject indica que o sujeito possui tipo desconhecido ou ID vazio.
- `ErrNilDB`: ErrNilDB indica que a conexao *sql.DB informada ao SQLStore e nula.
- `ErrNotFound`: ErrNotFound indica que o item de memoria ou correcao nao foi encontrado no tenant.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embutido contendo as migrations SQL
das tabelas ai_memory_items e ai_memory_corrections.

### Tipos

#### `type CorrectionRecord` (struct)

```go
type CorrectionRecord struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	AgentID         string    `json:"agent_id"`
	Input           string    `json:"input"`
	WrongOutput     string    `json:"wrong_output"`
	CorrectedOutput string    `json:"corrected_output"`
	Rule            string    `json:"rule"`
	CreatedAt       time.Time `json:"created_at"`
}
```

CorrectionRecord registra uma licao aprendida quando um humano corrige um agente.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `AgentID` (`string`) — tag ``json:"agent_id"``
- `Input` (`string`) — tag ``json:"input"``
- `WrongOutput` (`string`) — tag ``json:"wrong_output"``
- `CorrectedOutput` (`string`) — tag ``json:"corrected_output"``
- `Rule` (`string`) — tag ``json:"rule"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type Extractor` (interface)

```go
type Extractor interface {
	Extract(ctx context.Context, subject Subject, messages []ai.Message) ([]MemoryItem, error)
}
```

Extractor extrai itens de memoria automaticamente a partir de mensagens de uma sessao.

**Métodos da interface:**

- `Extract` (`func(ctx context.Context, subject Subject, messages []ai.Message) ([]MemoryItem, error)`)

#### `type LLMExtractor` (struct)

```go
type LLMExtractor struct {
	provider ai.Provider
	model    string
}
```

LLMExtractor implementa Extractor utilizando ai.StructuredOutput sobre um ai.Provider.

**Construtores:**

```go
func NewLLMExtractor(provider ai.Provider, model string) *LLMExtractor
```

- **Parâmetros:** `provider ai.Provider`, `model string`
- **Retornos:** `*LLMExtractor`

NewLLMExtractor cria um LLMExtractor sobre o ai.Provider informado.

**Métodos:**

```go
func (e *LLMExtractor) Extract(ctx context.Context, subject Subject, messages []ai.Message) ([]MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `messages []ai.Message`
- **Retornos:** `[]MemoryItem`, `error`

Extract analisa as mensagens da sessao usando ai.StructuredOutput e converte
o resultado em []MemoryItem associado ao sujeito informado.

#### `type MemoryItem` (struct)

```go
type MemoryItem struct {
	ID              string            `json:"id"`
	TenantID        string            `json:"tenant_id"`
	SubjectKind     SubjectKind       `json:"subject_kind"`
	SubjectID       string            `json:"subject_id"`
	Kind            MemoryKind        `json:"kind"`
	Key             string            `json:"key,omitempty"`
	Content         string            `json:"content"`
	Confidence      float64           `json:"confidence"`
	SourceSessionID string            `json:"source_session_id,omitempty"`
	Tags            []string          `json:"tags,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
	ExpiresAt       *time.Time        `json:"expires_at,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}
```

MemoryItem representa um registro persistente de memoria multi-tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `SubjectKind` (`SubjectKind`) — tag ``json:"subject_kind"``
- `SubjectID` (`string`) — tag ``json:"subject_id"``
- `Kind` (`MemoryKind`) — tag ``json:"kind"``
- `Key` (`string`) — tag ``json:"key,omitempty"``
- `Content` (`string`) — tag ``json:"content"``
- `Confidence` (`float64`) — tag ``json:"confidence"``
- `SourceSessionID` (`string`) — tag ``json:"source_session_id,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (m MemoryItem) Clone() MemoryItem
```

- **Retornos:** `MemoryItem`

Clone retorna uma copia profunda do MemoryItem.

```go
func (m MemoryItem) IsExpired(ref time.Time) bool
```

- **Parâmetros:** `ref time.Time`
- **Retornos:** `bool`

IsExpired informa se o item esta expirado em relacao ao instante ref.

```go
func (m MemoryItem) Subject() Subject
```

- **Retornos:** `Subject`

Subject retorna o Subject associado ao item.

#### `type MemoryKind` (named)

```go
type MemoryKind string
```

MemoryKind classifica a natureza de um item de memoria.

**Métodos:**

```go
func (k MemoryKind) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o tipo de memoria e reconhecido.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu          sync.RWMutex
	items       map[string]map[string]MemoryItem
	corrections map[string][]CorrectionRecord
}
```

MemoryStore e uma implementacao thread-safe em RAM de Store, isolada
estritamente por TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria um MemoryStore vazio pronto para uso.

**Métodos:**

```go
func (s *MemoryStore) Delete(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete remove um item individual pelo ID dentro do tenant.

```go
func (s *MemoryStore) DeleteBySubject(ctx context.Context, tenantID string, subject Subject) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `int64`, `error`

DeleteBySubject remove todos os itens de memoria de um sujeito no tenant (LGPD).

```go
func (s *MemoryStore) Get(ctx context.Context, tenantID, id string) (MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `MemoryItem`, `error`

Get busca um item por tenantID e id.

```go
func (s *MemoryStore) List(ctx context.Context, tenantID string, filter RecallFilter, now time.Time) ([]MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter RecallFilter`, `now time.Time`
- **Retornos:** `[]MemoryItem`, `error`

List retorna itens filtrados e ordenados por relevancia, confianca e recencia.

```go
func (s *MemoryStore) ListCorrections(ctx context.Context, tenantID, agentID string, limit int) ([]CorrectionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `agentID string`, `limit int`
- **Retornos:** `[]CorrectionRecord`, `error`

ListCorrections lista correcoes do tenant (opcionalmente filtradas por agentID),
da mais recente para a mais antiga.

```go
func (s *MemoryStore) PruneExpired(ctx context.Context, tenantID string, now time.Time) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `now time.Time`
- **Retornos:** `int64`, `error`

PruneExpired remove todos os itens expirados do tenant no instante now.

```go
func (s *MemoryStore) Save(ctx context.Context, item MemoryItem) (MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `item MemoryItem`
- **Retornos:** `MemoryItem`, `error`

Save persiste um MemoryItem. Se Key nao for vazia e ja existir um registro
com o mesmo (TenantID, SubjectKind, SubjectID, Kind, Key), atualiza esse
registro preservando ID e CreatedAt.

```go
func (s *MemoryStore) SaveCorrection(ctx context.Context, rec CorrectionRecord) (CorrectionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `rec CorrectionRecord`
- **Retornos:** `CorrectionRecord`, `error`

SaveCorrection armazena um registro de correcao isolado por tenant.

```go
func (s *MemoryStore) Update(ctx context.Context, item MemoryItem) (MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `item MemoryItem`
- **Retornos:** `MemoryItem`, `error`

Update substitui um item existente no tenant preservando CreatedAt.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configura o comportamento do Service.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock sobrescreve o relogio usado pelo Service para timestamps e expiracao.

```go
func WithExtractor(extractor Extractor) Option
```

- **Parâmetros:** `extractor Extractor`
- **Retornos:** `Option`

WithExtractor configura o extrator automatico usado em ExtractFromSession.

```go
func WithIDGenerator(gen func() string) Option
```

- **Parâmetros:** `gen func() string`
- **Retornos:** `Option`

WithIDGenerator sobrescreve o gerador de IDs para novos itens e correcoes.

#### `type RecallFilter` (struct)

```go
type RecallFilter struct {
	Subject        *Subject     `json:"subject,omitempty"`
	Kinds          []MemoryKind `json:"kinds,omitempty"`
	Tags           []string     `json:"tags,omitempty"`
	Query          string       `json:"query,omitempty"`
	IncludeExpired bool         `json:"include_expired,omitempty"`
	Limit          int          `json:"limit,omitempty"`
}
```

RecallFilter define criterios de busca e filtragem de itens de memoria.

**Campos:**

- `Subject` (`*Subject`) — tag ``json:"subject,omitempty"``
- `Kinds` (`[]MemoryKind`) — tag ``json:"kinds,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Query` (`string`) — tag ``json:"query,omitempty"``
- `IncludeExpired` (`bool`) — tag ``json:"include_expired,omitempty"``
- `Limit` (`int`) — tag ``json:"limit,omitempty"``

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db                   *sql.DB
	postgresPlaceholders bool
}
```

SQLStore implementa Store sobre *sql.DB (database/sql puro, zero CGO)
com isolamento estrito por tenant_id e suporte a '?' ou '$1'.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) *SQLStore
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`

NewSQLStore cria um SQLStore sobre a conexao *sql.DB informada.

**Métodos:**

```go
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete remove um item individual no tenant.

```go
func (s *SQLStore) DeleteBySubject(ctx context.Context, tenantID string, subject Subject) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `int64`, `error`

DeleteBySubject remove todos os itens de um sujeito dentro do tenant (LGPD).

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `MemoryItem`, `error`

Get busca um item por tenantID e id.

```go
func (s *SQLStore) List(ctx context.Context, tenantID string, filter RecallFilter, now time.Time) ([]MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter RecallFilter`, `now time.Time`
- **Retornos:** `[]MemoryItem`, `error`

List consulta itens do tenant com filtros SQL basicos e ordenacao em memoria
consistente com o MemoryStore.

```go
func (s *SQLStore) ListCorrections(ctx context.Context, tenantID, agentID string, limit int) ([]CorrectionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `agentID string`, `limit int`
- **Retornos:** `[]CorrectionRecord`, `error`

ListCorrections lista correcoes do tenant (opcionalmente filtradas por agentID).

```go
func (s *SQLStore) PruneExpired(ctx context.Context, tenantID string, now time.Time) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `now time.Time`
- **Retornos:** `int64`, `error`

PruneExpired remove itens expirados do tenant no instante now.

```go
func (s *SQLStore) Save(ctx context.Context, item MemoryItem) (MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `item MemoryItem`
- **Retornos:** `MemoryItem`, `error`

Save persiste um MemoryItem. Quando Key nao e vazia, verifica existencia por
(tenant_id, subject_kind, subject_id, kind, mem_key) e realiza upsert.

```go
func (s *SQLStore) SaveCorrection(ctx context.Context, rec CorrectionRecord) (CorrectionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `rec CorrectionRecord`
- **Retornos:** `CorrectionRecord`, `error`

SaveCorrection persiste um registro de correcao na tabela ai_memory_corrections.

```go
func (s *SQLStore) Update(ctx context.Context, item MemoryItem) (MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `item MemoryItem`
- **Retornos:** `MemoryItem`, `error`

Update atualiza um item existente no tenant.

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

WithPostgresPlaceholders habilita placeholders posicionais ($1, $2, ...)
para PostgreSQL. Por padrao o SQLStore usa placeholders '?'.

#### `type Service` (struct)

```go
type Service struct {
	store     Store
	clock     func() time.Time
	extractor Extractor
	idGen     func() string
}
```

Service orquestra a memoria em 3 camadas com isolamento multi-tenant
fail-closed via tenant.Require(ctx).

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService cria um Service usando o Store informado (ou NewMemoryStore quando nil).

**Métodos:**

```go
func (s *Service) BuildContextPrompt(ctx context.Context, subject Subject, agentID string, limit int) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `agentID string`, `limit int`
- **Retornos:** `string`, `error`

BuildContextPrompt monta um bloco em Markdown com fatos, preferencias e
correcoes recentes pronto para injetar no system prompt de ai/agents.

```go
func (s *Service) ExtractFromSession(ctx context.Context, subject Subject, sessionID string, messages []ai.Message) ([]MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `sessionID string`, `messages []ai.Message`
- **Retornos:** `[]MemoryItem`, `error`

ExtractFromSession executa o Extractor configurado sobre as mensagens de uma
sessao, persiste os itens via Remember e devolve os itens salvos.

```go
func (s *Service) Forget(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

Forget remove um item individual pelo ID no tenant do contexto.

```go
func (s *Service) ForgetSubject(ctx context.Context, subject Subject) (int64, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`
- **Retornos:** `int64`, `error`

ForgetSubject remove todos os itens de memoria de um sujeito no tenant (LGPD).

```go
func (s *Service) ListCorrections(ctx context.Context, agentID string, limit int) ([]CorrectionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `limit int`
- **Retornos:** `[]CorrectionRecord`, `error`

ListCorrections retorna as correcoes registradas para o tenant e agentID opcional.

```go
func (s *Service) PruneExpired(ctx context.Context) (int64, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `int64`, `error`

PruneExpired remove itens expirados do tenant no instante atual.

```go
func (s *Service) Recall(ctx context.Context, filter RecallFilter) ([]MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `filter RecallFilter`
- **Retornos:** `[]MemoryItem`, `error`

Recall busca itens de memoria do tenant filtrando por sujeito, tipos, tags,
termo textual e expiracao.

```go
func (s *Service) RecordCorrection(ctx context.Context, agentID, input, wrongOutput, correctedOutput, rule string) (CorrectionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `agentID string`, `input string`, `wrongOutput string`, `correctedOutput string`, `rule string`
- **Retornos:** `CorrectionRecord`, `error`

RecordCorrection registra uma licao aprendida apos correcao humana de um agente.

```go
func (s *Service) Remember(ctx context.Context, item MemoryItem) (MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `item MemoryItem`
- **Retornos:** `MemoryItem`, `error`

Remember grava um item de memoria no tenant do contexto. Se Key nao for vazia
e ja existir um item com o mesmo (Subject, Kind, Key), realiza upsert.

```go
func (s *Service) Update(ctx context.Context, item MemoryItem) (MemoryItem, error)
```

- **Parâmetros:** `ctx context.Context`, `item MemoryItem`
- **Retornos:** `MemoryItem`, `error`

Update atualiza um item existente no tenant do contexto.

#### `type Store` (interface)

```go
type Store interface {
	Save(ctx context.Context, item MemoryItem) (MemoryItem, error)
	Get(ctx context.Context, tenantID, id string) (MemoryItem, error)
	Update(ctx context.Context, item MemoryItem) (MemoryItem, error)
	Delete(ctx context.Context, tenantID, id string) error
	DeleteBySubject(ctx context.Context, tenantID string, subject Subject) (int64, error)
	List(ctx context.Context, tenantID string, filter RecallFilter, now time.Time) ([]MemoryItem, error)
	PruneExpired(ctx context.Context, tenantID string, now time.Time) (int64, error)
	SaveCorrection(ctx context.Context, rec CorrectionRecord) (CorrectionRecord, error)
	ListCorrections(ctx context.Context, tenantID, agentID string, limit int) ([]CorrectionRecord, error)
}
```

Store define o contrato de persistencia multi-tenant para itens de memoria
e registros de correcao.

**Métodos da interface:**

- `Save` (`func(ctx context.Context, item MemoryItem) (MemoryItem, error)`)
- `Get` (`func(ctx context.Context, tenantID, id string) (MemoryItem, error)`)
- `Update` (`func(ctx context.Context, item MemoryItem) (MemoryItem, error)`)
- `Delete` (`func(ctx context.Context, tenantID, id string) error`)
- `DeleteBySubject` (`func(ctx context.Context, tenantID string, subject Subject) (int64, error)`)
- `List` (`func(ctx context.Context, tenantID string, filter RecallFilter, now time.Time) ([]MemoryItem, error)`)
- `PruneExpired` (`func(ctx context.Context, tenantID string, now time.Time) (int64, error)`)
- `SaveCorrection` (`func(ctx context.Context, rec CorrectionRecord) (CorrectionRecord, error)`)
- `ListCorrections` (`func(ctx context.Context, tenantID, agentID string, limit int) ([]CorrectionRecord, error)`)

#### `type Subject` (struct)

```go
type Subject struct {
	Kind SubjectKind `json:"kind"`
	ID   string      `json:"id"`
}
```

Subject identifica de forma univoca o proprietario de um item de memoria.

**Campos:**

- `Kind` (`SubjectKind`) — tag ``json:"kind"``
- `ID` (`string`) — tag ``json:"id"``

**Métodos:**

```go
func (s Subject) Validate() error
```

- **Retornos:** `error`

Validate verifica se Kind e valido e ID nao e vazio.

#### `type SubjectKind` (named)

```go
type SubjectKind string
```

SubjectKind classifica a entidade proprietaria de uma memoria.

**Métodos:**

```go
func (k SubjectKind) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o tipo de sujeito e reconhecido.

