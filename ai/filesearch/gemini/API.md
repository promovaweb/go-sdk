# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/filesearch/gemini`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 17 tipo(s), 5 função(ões), 21 método(s), 3 constante(s), 5 variável(is)

## Pacote `gemini`

```go
import "github.com/promovaweb/go-sdk/ai/filesearch/gemini"
```

Package gemini fornece um cliente e camada de persistência de metadados
para a Gemini File Search API (RAG/busca vetorial gerenciada), com isolamento
multi-tenant fail-closed via core/tenant e zero dependências externas.

### Constantes

- `DefaultBaseURL` = `"https://generativelanguage.googleapis.com"`: DefaultBaseURL é o endpoint padrão da Gemini API.
- `DefaultMIMEType` = `"application/octet-stream"`: DefaultMIMEType é o tipo MIME padrão quando não informado no upload.
- `DefaultModel` = `"gemini-2.5-flash"`: DefaultModel é o modelo padrão utilizado em consultas File Search.

### Variáveis e Erros

- `ErrEmptyAPIKey`: ErrEmptyAPIKey indica que Config.APIKey não foi informada.
- `ErrInvalidRequest`: ErrInvalidRequest indica parâmetros inválidos em uma operação.
- `ErrNilStore`: ErrNilStore indica que nenhum MetadataStore foi fornecido.
- `ErrNoStores`: ErrNoStores indica que nenhum File Search Store foi informado ou encontrado para o tenant.
- `ErrNotFound`: ErrNotFound indica que o documento não foi encontrado para o tenant atual.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Err        error
}
```

APIError representa uma falha HTTP ou de transporte da Gemini API com redação automática da APIKey.

**Campos:**

- `StatusCode` (`int`)
- `Code` (`string`)
- `Message` (`string`)
- `Err` (`error`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implementa a interface error.

```go
func (e *APIError) Retryable() bool
```

- **Retornos:** `bool`

Retryable indica se o erro é potencialmente transitório (HTTP 429 ou 5xx).

```go
func (e *APIError) Unwrap() error
```

- **Retornos:** `error`

Unwrap retorna o erro subjacente.

#### `type Citation` (struct)

```go
type Citation struct {
	Title        string  `json:"title,omitempty"`
	URI          string  `json:"uri,omitempty"`
	Text         string  `json:"text,omitempty"`
	StoreName    string  `json:"store_name,omitempty"`
	DocumentName string  `json:"document_name,omitempty"`
	Confidence   float64 `json:"confidence,omitempty"`
}
```

Citation representa um trecho de fundamentação (grounding chunk) retornado pelo File Search.

**Campos:**

- `Title` (`string`) — tag ``json:"title,omitempty"``
- `URI` (`string`) — tag ``json:"uri,omitempty"``
- `Text` (`string`) — tag ``json:"text,omitempty"``
- `StoreName` (`string`) — tag ``json:"store_name,omitempty"``
- `DocumentName` (`string`) — tag ``json:"document_name,omitempty"``
- `Confidence` (`float64`) — tag ``json:"confidence,omitempty"``

#### `type Client` (struct)

```go
type Client struct {
	apiKey       string
	baseURL      string
	defaultModel string
	store        MetadataStore
	httpClient   *http.Client
	clock        func() time.Time
}
```

Client encapsula chamadas HTTP à Gemini File Search API e a persistência local
de metadados por tenant.

**Construtores:**

```go
func New(cfg Config, store MetadataStore, opts ...Option) (*Client, error)
```

- **Parâmetros:** `cfg Config`, `store MetadataStore`, `opts ...Option`
- **Retornos:** `*Client`, `error`

New cria um novo Client pronto para uso concorrente.

**Métodos:**

```go
func (c *Client) CreateStore(ctx context.Context, displayName string) (Store, error)
```

- **Parâmetros:** `ctx context.Context`, `displayName string`
- **Retornos:** `Store`, `error`

CreateStore cria um novo File Search Store na Gemini API (fail-closed via tenant.Require).

```go
func (c *Client) DeleteDocument(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

DeleteDocument remove o documento remotamente na Gemini API e localmente no MetadataStore.

```go
func (c *Client) DeleteStore(ctx context.Context, storeName string, force bool) error
```

- **Parâmetros:** `ctx context.Context`, `storeName string`, `force bool`
- **Retornos:** `error`

DeleteStore remove um File Search Store na Gemini API (fail-closed via tenant.Require).

```go
func (c *Client) ListDocuments(ctx context.Context, filter ListFilter) ([]Document, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListFilter`
- **Retornos:** `[]Document`, `error`

ListDocuments consulta o MetadataStore aplicando filtros no namespace do tenant atual.

```go
func (c *Client) Query(ctx context.Context, req QueryRequest) (QueryResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req QueryRequest`
- **Retornos:** `QueryResponse`, `error`

Query executa generateContent com a tool file_search apontando para os stores do tenant
e extrai o texto de resposta, citações de grounding e contabilidade de uso.

```go
func (c *Client) UploadDocument(ctx context.Context, req UploadRequest) (UploadResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req UploadRequest`
- **Retornos:** `UploadResult`, `error`

UploadDocument calcula o SHA-256 para deduplicação por tenant+store, envia o arquivo
via multipart para a Gemini File Search API e persiste os metadados no MetadataStore.

#### `type Config` (struct)

```go
type Config struct {
	// APIKey é a chave da Gemini API (obrigatória; redigida automaticamente em erros).
	APIKey string
	// BaseURL é a URL base da API (padrão https://generativelanguage.googleapis.com).
	BaseURL string
	// DefaultModel é o modelo padrão usado em Query (padrão gemini-2.5-flash).
	DefaultModel string
}
```

Config define a configuração do cliente Gemini File Search.

**Campos:**

- `APIKey` (`string`): APIKey é a chave da Gemini API (obrigatória; redigida automaticamente em erros).
- `BaseURL` (`string`): BaseURL é a URL base da API (padrão https://generativelanguage.googleapis.com).
- `DefaultModel` (`string`): DefaultModel é o modelo padrão usado em Query (padrão gemini-2.5-flash).

#### `type Document` (struct)

```go
type Document struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	StoreName      string            `json:"store_name"`
	RemoteFileName string            `json:"remote_file_name"`
	DisplayName    string            `json:"display_name"`
	MIMEType       string            `json:"mime_type"`
	SizeBytes      int64             `json:"size_bytes"`
	SHA256         string            `json:"sha256"`
	Status         DocumentStatus    `json:"status"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}
```

Document representa os metadados locais de um documento enviado ao Gemini File Search.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `StoreName` (`string`) — tag ``json:"store_name"``
- `RemoteFileName` (`string`) — tag ``json:"remote_file_name"``
- `DisplayName` (`string`) — tag ``json:"display_name"``
- `MIMEType` (`string`) — tag ``json:"mime_type"``
- `SizeBytes` (`int64`) — tag ``json:"size_bytes"``
- `SHA256` (`string`) — tag ``json:"sha256"``
- `Status` (`DocumentStatus`) — tag ``json:"status"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (d Document) Clone() Document
```

- **Retornos:** `Document`

Clone retorna uma cópia profunda segura para uso concorrente.

#### `type DocumentStatus` (named)

```go
type DocumentStatus string
```

DocumentStatus representa o estado de um documento indexado no File Search.

#### `type ListFilter` (struct)

```go
type ListFilter struct {
	StoreName string
	Status    DocumentStatus
	SHA256    string
	Limit     int
	Offset    int
}
```

ListFilter define filtros para consulta no MetadataStore.

**Campos:**

- `StoreName` (`string`)
- `Status` (`DocumentStatus`)
- `SHA256` (`string`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type MemoryMetadataStore` (struct)

```go
type MemoryMetadataStore struct {
	mu   sync.RWMutex
	docs map[string]map[string]Document // tenantID -> docID -> Document
}
```

MemoryMetadataStore implementa MetadataStore em memória de forma thread-safe,
isolando estritamente os registros por TenantID.

**Construtores:**

```go
func NewMemoryMetadataStore() *MemoryMetadataStore
```

- **Retornos:** `*MemoryMetadataStore`

NewMemoryMetadataStore cria um novo armazenamento de metadados em memória.

**Métodos:**

```go
func (s *MemoryMetadataStore) DeleteDocument(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

DeleteDocument remove um documento pelo ID dentro do tenant atual.

```go
func (s *MemoryMetadataStore) FindBySHA256(ctx context.Context, storeName, sha256Hex string) (Document, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `storeName string`, `sha256Hex string`
- **Retornos:** `Document`, `bool`, `error`

FindBySHA256 procura um documento ativo/existente pelo par (storeName, sha256) no tenant atual.

```go
func (s *MemoryMetadataStore) GetDocument(ctx context.Context, id string) (Document, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Document`, `error`

GetDocument retorna um documento pelo ID dentro do tenant atual.

```go
func (s *MemoryMetadataStore) ListDocuments(ctx context.Context, filter ListFilter) ([]Document, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListFilter`
- **Retornos:** `[]Document`, `error`

ListDocuments lista documentos do tenant atual aplicando os filtros informados.

```go
func (s *MemoryMetadataStore) SaveDocument(ctx context.Context, doc Document) error
```

- **Parâmetros:** `ctx context.Context`, `doc Document`
- **Retornos:** `error`

SaveDocument salva ou atualiza um documento no namespace do tenant atual.

#### `type MetadataStore` (interface)

```go
type MetadataStore interface {
	SaveDocument(ctx context.Context, doc Document) error
	GetDocument(ctx context.Context, id string) (Document, error)
	FindBySHA256(ctx context.Context, storeName, sha256Hex string) (Document, bool, error)
	ListDocuments(ctx context.Context, filter ListFilter) ([]Document, error)
	DeleteDocument(ctx context.Context, id string) error
}
```

MetadataStore define a persistência local de metadados dos documentos
enviados ao Gemini File Search, sempre isolada por TenantID via tenant.Require(ctx).

**Métodos da interface:**

- `SaveDocument` (`func(ctx context.Context, doc Document) error`)
- `GetDocument` (`func(ctx context.Context, id string) (Document, error)`)
- `FindBySHA256` (`func(ctx context.Context, storeName, sha256Hex string) (Document, bool, error)`)
- `ListDocuments` (`func(ctx context.Context, filter ListFilter) ([]Document, error)`)
- `DeleteDocument` (`func(ctx context.Context, id string) error`)

#### `type Option` (named)

```go
type Option func(*Client)
```

Option configura dependências opcionais do Client.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock injeta uma função de relógio para timestamps determinísticos em testes.

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient injeta um *http.Client customizado.

#### `type QueryRequest` (struct)

```go
type QueryRequest struct {
	// Model opcional; usa Config.DefaultModel quando vazio.
	Model string
	// Prompt é a pergunta ou instrução principal do usuário.
	Prompt string
	// SystemInstruction opcional para orientar o comportamento do modelo.
	SystemInstruction string
	// StoreNames lista os File Search Stores consultados. Se vazio, resolve os stores ativos do tenant no MetadataStore.
	StoreNames []string
	// MetadataFilter filtro opcional de metadados aceito pela tool file_search.
	MetadataFilter string
	// Temperature opcional para geração.
	Temperature *float64
	// MaxOutputTokens opcional para limitar tokens de saída.
	MaxOutputTokens int
}
```

QueryRequest define os parâmetros de uma consulta RAG via File Search.

**Campos:**

- `Model` (`string`): Model opcional; usa Config.DefaultModel quando vazio.
- `Prompt` (`string`): Prompt é a pergunta ou instrução principal do usuário.
- `SystemInstruction` (`string`): SystemInstruction opcional para orientar o comportamento do modelo.
- `StoreNames` (`[]string`): StoreNames lista os File Search Stores consultados. Se vazio, resolve os stores ativos do tenant no MetadataStore.
- `MetadataFilter` (`string`): MetadataFilter filtro opcional de metadados aceito pela tool file_search.
- `Temperature` (`*float64`): Temperature opcional para geração.
- `MaxOutputTokens` (`int`): MaxOutputTokens opcional para limitar tokens de saída.

#### `type QueryResponse` (struct)

```go
type QueryResponse struct {
	Text      string     `json:"text"`
	Model     string     `json:"model"`
	Citations []Citation `json:"citations,omitempty"`
	Usage     Usage      `json:"usage"`
}
```

QueryResponse contém o texto gerado, citações de grounding e contabilidade de uso.

**Campos:**

- `Text` (`string`) — tag ``json:"text"``
- `Model` (`string`) — tag ``json:"model"``
- `Citations` (`[]Citation`) — tag ``json:"citations,omitempty"``
- `Usage` (`Usage`) — tag ``json:"usage"``

#### `type SQLMetadataStore` (struct)

```go
type SQLMetadataStore struct {
	db *sql.DB
}
```

SQLMetadataStore implementa MetadataStore sobre *sql.DB utilizando a tabela
ai_filesearch_documents com isolamento estrito por tenant_id.

**Construtores:**

```go
func NewSQLMetadataStore(db *sql.DB) (*SQLMetadataStore, error)
```

- **Parâmetros:** `db *sql.DB`
- **Retornos:** `*SQLMetadataStore`, `error`

NewSQLMetadataStore cria um MetadataStore respaldado por *sql.DB.

**Métodos:**

```go
func (s *SQLMetadataStore) DeleteDocument(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

DeleteDocument remove um documento pelo ID garantindo isolamento por tenant_id.

```go
func (s *SQLMetadataStore) EnsureSchema(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

EnsureSchema cria a tabela ai_filesearch_documents e o índice de deduplicação caso não existam.

```go
func (s *SQLMetadataStore) FindBySHA256(ctx context.Context, storeName, sha256Hex string) (Document, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `storeName string`, `sha256Hex string`
- **Retornos:** `Document`, `bool`, `error`

FindBySHA256 procura um documento não deletado pelo par (storeName, sha256) no tenant atual.

```go
func (s *SQLMetadataStore) GetDocument(ctx context.Context, id string) (Document, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Document`, `error`

GetDocument busca um documento pelo ID garantindo isolamento por tenant_id.

```go
func (s *SQLMetadataStore) ListDocuments(ctx context.Context, filter ListFilter) ([]Document, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListFilter`
- **Retornos:** `[]Document`, `error`

ListDocuments lista documentos do tenant atual com filtros opcionais.

```go
func (s *SQLMetadataStore) SaveDocument(ctx context.Context, doc Document) error
```

- **Parâmetros:** `ctx context.Context`, `doc Document`
- **Retornos:** `error`

SaveDocument insere ou substitui o registro na tabela ai_filesearch_documents para o tenant atual.

#### `type Store` (struct)

```go
type Store struct {
	Name        string    `json:"name"`
	DisplayName string    `json:"displayName,omitempty"`
	CreateTime  time.Time `json:"createTime,omitempty"`
	UpdateTime  time.Time `json:"updateTime,omitempty"`
}
```

Store representa um File Search Store remoto na Gemini API.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `DisplayName` (`string`) — tag ``json:"displayName,omitempty"``
- `CreateTime` (`time.Time`) — tag ``json:"createTime,omitempty"``
- `UpdateTime` (`time.Time`) — tag ``json:"updateTime,omitempty"``

#### `type UploadRequest` (struct)

```go
type UploadRequest struct {
	// ID opcional do documento local. Se vazio, um identificador aleatório é gerado.
	ID string
	// StoreName é o nome do store (ex.: "fileSearchStores/abc123").
	StoreName string
	// DisplayName é o nome legível do documento.
	DisplayName string
	// MIMEType é o tipo MIME do conteúdo (padrão application/octet-stream).
	MIMEType string
	// Content fornece os bytes do arquivo. Se nil, Data será usado.
	Content io.Reader
	// Data fornece os bytes diretamente quando Content é nil.
	Data []byte
	// Metadata são pares chave-valor persistidos localmente e enviados como metadados customizados.
	Metadata map[string]string
}
```

UploadRequest define os parâmetros de envio de um documento para um File Search Store.

**Campos:**

- `ID` (`string`): ID opcional do documento local. Se vazio, um identificador aleatório é gerado.
- `StoreName` (`string`): StoreName é o nome do store (ex.: "fileSearchStores/abc123").
- `DisplayName` (`string`): DisplayName é o nome legível do documento.
- `MIMEType` (`string`): MIMEType é o tipo MIME do conteúdo (padrão application/octet-stream).
- `Content` (`io.Reader`): Content fornece os bytes do arquivo. Se nil, Data será usado.
- `Data` (`[]byte`): Data fornece os bytes diretamente quando Content é nil.
- `Metadata` (`map[string]string`): Metadata são pares chave-valor persistidos localmente e enviados como metadados customizados.

#### `type UploadResult` (struct)

```go
type UploadResult struct {
	Document     Document
	Deduplicated bool
}
```

UploadResult representa o resultado de UploadDocument.

**Campos:**

- `Document` (`Document`)
- `Deduplicated` (`bool`)

#### `type Usage` (struct)

```go
type Usage struct {
	PromptTokens     int64 `json:"prompt_tokens"`
	CandidatesTokens int64 `json:"candidates_tokens"`
	TotalTokens      int64 `json:"total_tokens"`
}
```

Usage contabiliza tokens reportados pela Gemini API em inteiros.

**Campos:**

- `PromptTokens` (`int64`) — tag ``json:"prompt_tokens"``
- `CandidatesTokens` (`int64`) — tag ``json:"candidates_tokens"``
- `TotalTokens` (`int64`) — tag ``json:"total_tokens"``

