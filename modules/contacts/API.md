# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/contacts`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 11 tipo(s), 11 função(ões), 30 método(s), 0 constante(s), 10 variável(is)

## Pacote `contacts`

```go
import "github.com/promovaweb/go-sdk/modules/contacts"
```

### Variáveis e Erros

- `ErrDuplicateEmail`: ErrDuplicateEmail indica que já existe outro contato com o mesmo e-mail no tenant.
- `ErrDuplicatePhone`: ErrDuplicatePhone indica que já existe outro contato com o mesmo telefone no tenant.
- `ErrInvalidContact`: ErrInvalidContact indica que o contato não possui dados mínimos de identificação.
- `ErrInvalidContactID`: ErrInvalidContactID indica que o identificador do contato é vazio.
- `ErrInvalidEmail`: ErrInvalidEmail indica que o endereço de e-mail informado é inválido.
- `ErrInvalidHandle`: ErrInvalidHandle indica que o handle informado é inválido.
- `ErrInvalidPhone`: ErrInvalidPhone indica que o telefone informado é inválido.
- `ErrNilDB`: ErrNilDB indicates that a nil *sql.DB was provided to NewSQLStore.
- `ErrNotFound`: ErrNotFound indica que o contato não foi encontrado no tenant informado.
- `ErrSameContact`: ErrSameContact indica tentativa de mesclar um contato com ele mesmo.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

```go
func NormalizeEmail(email string) string
```

- **Parâmetros:** `email string`
- **Retornos:** `string`

NormalizeEmail remove espaços nas extremidades e converte o e-mail para minúsculas.

```go
func NormalizeHandle(handle string) string
```

- **Parâmetros:** `handle string`
- **Retornos:** `string`

NormalizeHandle normaliza handles (ex: "@usuario") em minúsculas com prefixo '@'.

```go
func NormalizePhone(phone string) string
```

- **Parâmetros:** `phone string`
- **Retornos:** `string`

NormalizePhone mantém apenas dígitos e preserva o prefixo '+' quando presente no início.

```go
func NormalizeTags(tags []string) []string
```

- **Parâmetros:** `tags []string`
- **Retornos:** `[]string`

NormalizeTags remove espaços, descarta itens vazios e deduplica preservando a ordem.

### Tipos

#### `type Contact` (struct)

```go
type Contact struct {
	ID           string
	TenantID     string
	Name         string
	Email        string
	Phone        string
	Handle       string
	Company      string
	Role         string
	OwnerID      string
	Tags         []string
	CustomFields map[string]string
	Notes        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
```

Contact representa um contato isolado por tenant.

**Campos:**

- `ID` (`string`)
- `TenantID` (`string`)
- `Name` (`string`)
- `Email` (`string`)
- `Phone` (`string`)
- `Handle` (`string`)
- `Company` (`string`)
- `Role` (`string`)
- `OwnerID` (`string`)
- `Tags` (`[]string`)
- `CustomFields` (`map[string]string`)
- `Notes` (`string`)
- `CreatedAt` (`time.Time`)
- `UpdatedAt` (`time.Time`)

**Métodos:**

```go
func (c Contact) Clone() Contact
```

- **Retornos:** `Contact`

Clone retorna uma cópia profunda do contato para evitar mutações concorrentes.

#### `type DeduplicateStrategy` (named)

```go
type DeduplicateStrategy string
```

DeduplicateStrategy define como a importação CSV deduplica contatos no mesmo tenant.

#### `type Filter` (struct)

```go
type Filter struct {
	Query   string
	OwnerID string
	Tag     string
	Limit   int
	Offset  int
}
```

Filter define critérios de busca e paginação para listagem de contatos.

**Campos:**

- `Query` (`string`)
- `OwnerID` (`string`)
- `Tag` (`string`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type ImportOptions` (struct)

```go
type ImportOptions struct {
	// ReadOptions repassa opções de leitura ao leitor streaming de infra/csv.
	ReadOptions csv.ReadOptions
	// Deduplicate define a estratégia de deduplicação (padrão: DeduplicateEmailOrPhone).
	Deduplicate DeduplicateStrategy
	// DefaultTags são adicionadas a todos os contatos importados.
	DefaultTags []string
	// DefaultOwnerID é aplicado quando a linha CSV não especifica owner_id.
	DefaultOwnerID string
}
```

ImportOptions configura a importação de contatos via CSV.

**Campos:**

- `ReadOptions` (`csv.ReadOptions`): ReadOptions repassa opções de leitura ao leitor streaming de infra/csv.
- `Deduplicate` (`DeduplicateStrategy`): Deduplicate define a estratégia de deduplicação (padrão: DeduplicateEmailOrPhone).
- `DefaultTags` (`[]string`): DefaultTags são adicionadas a todos os contatos importados.
- `DefaultOwnerID` (`string`): DefaultOwnerID é aplicado quando a linha CSV não especifica owner_id.

#### `type ImportResult` (struct)

```go
type ImportResult struct {
	Report  csv.ImportReport
	Created int
	Updated int
}
```

ImportResult resume o resultado da importação CSV de contatos.

**Campos:**

- `Report` (`csv.ImportReport`)
- `Created` (`int`)
- `Updated` (`int`)

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}
```

MemoryStore é uma implementação em memória thread-safe de Store,
com isolamento estrito por TenantID e unicidade de e-mail e telefone por tenant.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria uma nova instância de MemoryStore pronta para uso.

**Métodos:**

```go
func (m *MemoryStore) Create(_ context.Context, contact Contact) (Contact, error)
```

- **Parâmetros:** `_ context.Context`, `contact Contact`
- **Retornos:** `Contact`, `error`

Create persiste um novo contato garantindo unicidade de e-mail e telefone no tenant.

```go
func (m *MemoryStore) Delete(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete remove um contato e limpa seus índices únicos no tenant.

```go
func (m *MemoryStore) FindByEmail(_ context.Context, tenantID, email string) (Contact, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `email string`
- **Retornos:** `Contact`, `error`

FindByEmail busca um contato pelo e-mail normalizado no tenant informado.

```go
func (m *MemoryStore) FindByHandle(_ context.Context, tenantID, handle string) (Contact, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `handle string`
- **Retornos:** `Contact`, `error`

FindByHandle busca um contato pelo handle normalizado no tenant informado.

```go
func (m *MemoryStore) FindByPhone(_ context.Context, tenantID, phone string) (Contact, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `phone string`
- **Retornos:** `Contact`, `error`

FindByPhone busca um contato pelo telefone normalizado no tenant informado.

```go
func (m *MemoryStore) Get(_ context.Context, tenantID, id string) (Contact, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Contact`, `error`

Get retorna um contato pelo ID dentro do tenant informado.

```go
func (m *MemoryStore) List(_ context.Context, tenantID string, filter Filter) ([]Contact, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter Filter`
- **Retornos:** `[]Contact`, `error`

List retorna os contatos do tenant filtrados por Query, OwnerID, Tag e paginados por Offset/Limit.

```go
func (m *MemoryStore) Update(_ context.Context, contact Contact) (Contact, error)
```

- **Parâmetros:** `_ context.Context`, `contact Contact`
- **Retornos:** `Contact`, `error`

Update atualiza um contato existente e seus índices únicos no tenant.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configura o comportamento de Service.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock define o relógio usado para preencher CreatedAt e UpdatedAt.

```go
func WithIDGenerator(gen func() string) Option
```

- **Parâmetros:** `gen func() string`
- **Retornos:** `Option`

WithIDGenerator define o gerador de IDs usado quando Create recebe ID vazio.

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configures a SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
PostgreSQL $1, $2, ... numbered parameters.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implements Store over *sql.DB using standard SQL with zero CGO.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore backed by db.

**Métodos:**

```go
func (s *SQLStore) Create(ctx context.Context, contact Contact) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `contact Contact`
- **Retornos:** `Contact`, `error`

Create inserts a new contact enforcing per-tenant uniqueness of email and phone.

```go
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete removes a contact by ID within tenantID.

```go
func (s *SQLStore) FindByEmail(ctx context.Context, tenantID, email string) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `email string`
- **Retornos:** `Contact`, `error`

FindByEmail retrieves a contact by normalized email within tenantID.

```go
func (s *SQLStore) FindByHandle(ctx context.Context, tenantID, handle string) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `handle string`
- **Retornos:** `Contact`, `error`

FindByHandle retrieves a contact by normalized handle within tenantID.

```go
func (s *SQLStore) FindByPhone(ctx context.Context, tenantID, phone string) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `phone string`
- **Retornos:** `Contact`, `error`

FindByPhone retrieves a contact by normalized phone within tenantID.

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Contact`, `error`

Get retrieves a contact by ID within tenantID.

```go
func (s *SQLStore) List(ctx context.Context, tenantID string, filter Filter) ([]Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter Filter`
- **Retornos:** `[]Contact`, `error`

List returns contacts belonging to tenantID matching filter, ordered by CreatedAt then ID.

```go
func (s *SQLStore) Update(ctx context.Context, contact Contact) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `contact Contact`
- **Retornos:** `Contact`, `error`

Update persists changes to an existing contact within its tenant.

#### `type Service` (struct)

```go
type Service struct {
	store Store
	clock func() time.Time
	idGen func() string
}
```

Service encapsula as regras de negócio multi-tenant de gestão de contatos.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService cria um novo Service. Se store for nil, usa NewMemoryStore().

**Métodos:**

```go
func (s *Service) Create(ctx context.Context, contact Contact) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `contact Contact`
- **Retornos:** `Contact`, `error`

Create cria um novo contato no tenant do contexto.

```go
func (s *Service) Delete(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

Delete remove um contato pelo ID dentro do tenant do contexto.

```go
func (s *Service) ExportCSV(ctx context.Context, w io.Writer, filter Filter, opts ...csv.WriteOptions) error
```

- **Parâmetros:** `ctx context.Context`, `w io.Writer`, `filter Filter`, `opts ...csv.WriteOptions`
- **Retornos:** `error`

ExportCSV exporta os contatos filtrados do tenant para um stream CSV usando infra/csv.
Por padrão, ativa proteção contra CSV Formula Injection (SanitizeFormulas: true).

```go
func (s *Service) FindByEmail(ctx context.Context, email string) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `email string`
- **Retornos:** `Contact`, `error`

FindByEmail busca um contato pelo e-mail normalizado no tenant do contexto.

```go
func (s *Service) FindByHandle(ctx context.Context, handle string) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `handle string`
- **Retornos:** `Contact`, `error`

FindByHandle busca um contato pelo handle normalizado no tenant do contexto.

```go
func (s *Service) FindByPhone(ctx context.Context, phone string) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `phone string`
- **Retornos:** `Contact`, `error`

FindByPhone busca um contato pelo telefone normalizado no tenant do contexto.

```go
func (s *Service) Get(ctx context.Context, id string) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Contact`, `error`

Get retorna um contato pelo ID dentro do tenant do contexto.

```go
func (s *Service) ImportCSV(ctx context.Context, r io.Reader, opts ImportOptions) (ImportResult, error)
```

- **Parâmetros:** `ctx context.Context`, `r io.Reader`, `opts ImportOptions`
- **Retornos:** `ImportResult`, `error`

ImportCSV importa contatos a partir de um stream CSV usando infra/csv.
Suporta detecção automática de delimitador (',' ou ';') e BOM UTF-8.

```go
func (s *Service) List(ctx context.Context, filter Filter) ([]Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `filter Filter`
- **Retornos:** `[]Contact`, `error`

List retorna os contatos do tenant do contexto aplicando os filtros informados.

```go
func (s *Service) Merge(ctx context.Context, primaryID, duplicateID string) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `primaryID string`, `duplicateID string`
- **Retornos:** `Contact`, `error`

Merge mescla os dados do contato duplicado no contato principal e remove o duplicado.
Campos já preenchidos no principal têm precedência; tags e custom fields são combinados.

```go
func (s *Service) Update(ctx context.Context, contact Contact) (Contact, error)
```

- **Parâmetros:** `ctx context.Context`, `contact Contact`
- **Retornos:** `Contact`, `error`

Update atualiza um contato existente no tenant do contexto preservando CreatedAt.

```go
func (s *Service) UpsertByEmail(ctx context.Context, contact Contact) (Contact, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `contact Contact`
- **Retornos:** `Contact`, `bool`, `error`

UpsertByEmail cria ou atualiza um contato deduplicando pelo e-mail no tenant do contexto.
Retorna o contato resultante e true quando um novo registro foi criado.

```go
func (s *Service) UpsertByPhone(ctx context.Context, contact Contact) (Contact, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `contact Contact`
- **Retornos:** `Contact`, `bool`, `error`

UpsertByPhone cria ou atualiza um contato deduplicando pelo telefone no tenant do contexto.
Retorna o contato resultante e true quando um novo registro foi criado.

#### `type Store` (interface)

```go
type Store interface {
	Create(ctx context.Context, contact Contact) (Contact, error)
	Get(ctx context.Context, tenantID, id string) (Contact, error)
	FindByEmail(ctx context.Context, tenantID, email string) (Contact, error)
	FindByPhone(ctx context.Context, tenantID, phone string) (Contact, error)
	FindByHandle(ctx context.Context, tenantID, handle string) (Contact, error)
	Update(ctx context.Context, contact Contact) (Contact, error)
	Delete(ctx context.Context, tenantID, id string) error
	List(ctx context.Context, tenantID string, filter Filter) ([]Contact, error)
}
```

Store define o contrato de persistência multi-tenant de contatos.

**Métodos da interface:**

- `Create` (`func(ctx context.Context, contact Contact) (Contact, error)`)
- `Get` (`func(ctx context.Context, tenantID, id string) (Contact, error)`)
- `FindByEmail` (`func(ctx context.Context, tenantID, email string) (Contact, error)`)
- `FindByPhone` (`func(ctx context.Context, tenantID, phone string) (Contact, error)`)
- `FindByHandle` (`func(ctx context.Context, tenantID, handle string) (Contact, error)`)
- `Update` (`func(ctx context.Context, contact Contact) (Contact, error)`)
- `Delete` (`func(ctx context.Context, tenantID, id string) error`)
- `List` (`func(ctx context.Context, tenantID string, filter Filter) ([]Contact, error)`)

