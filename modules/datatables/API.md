# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/datatables`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 28 tipo(s), 15 função(ões), 58 método(s), 10 constante(s), 5 variável(is)

## Pacote `datatables`

```go
import "github.com/promovaweb/go-sdk/modules/datatables"
```

Package datatables fornece tabelas dinâmicas e coleções JSON em tempo real
com isolamento multi-tenant fail-closed para usuários e agentes de IA.

O módulo suporta dois modos complementares de operação sobre um schema SQL
fixo e 100% portável (PostgreSQL, SQLite, MySQL/MariaDB e Cloudflare D1):

  - ModeStructured: schema tipado definido em Columns ([]Column) com 14 tipos
    de dados (text, textarea, integer, number, money_cents em int64, boolean,
    date, datetime, select, multi_select, email, url, json e relation),
    validação estrita (Required, Unique, Options, DefaultValue), evolução ao
    vivo de colunas (AddColumn, UpdateColumn, RemoveColumn, ReorderColumns) e
    importação/exportação CSV segura via infra/csv.
  - ModeDocument: coleção JSON livre sem necessidade de declarar colunas
    previamente, aceitando documentos aninhados arbitrários, validação parcial
    opcional por JSONSchema, atualização incremental via JSON Merge Patch
    (RFC 7396) em PatchRow e inferência automática de schema estruturado a
    partir dos documentos existentes com InferColumns.

Além do CRUD completo (InsertRow, InsertRows, GetRow, UpdateRow, PatchRow,
UpsertRow, DeleteRow e DeleteRows), o pacote inclui um motor de consultas e
agregações com suporte a caminhos dot-notation (ex.: customer.address.city),
filtros compostos AND/OR, busca textual, ordenação multi-campo, paginação,
agregações (count, sum, avg, min, max) com GroupBy, exportação de JSON Schema,
emissão de eventos em runtime/events e persistência em MemoryStore ou SQLStore
com pushdown SQL opcional por dialeto (WithDialect).

### Constantes

- `TopicRowCreated` = `"datatables.row.created"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicRowDeleted` = `"datatables.row.deleted"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicRowUpdated` = `"datatables.row.updated"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicTableColumnAdded` = `"datatables.table.column_added"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicTableColumnOrder` = `"datatables.table.columns_reordered"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicTableColumnRemoved` = `"datatables.table.column_removed"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicTableColumnUpdated` = `"datatables.table.column_updated"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicTableCreated` = `"datatables.table.created"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicTableDeleted` = `"datatables.table.deleted"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicTableUpdated` = `"datatables.table.updated"`: Tópicos de eventos publicados no runtime/events.Bus.

### Variáveis e Erros

- `ErrAlreadyExists`: ErrAlreadyExists indica conflito de slug de tabela ou chave de coluna duplicada.
- `ErrNilDB`: ErrNilDB indica que NewSQLStore recebeu um *sql.DB nulo.
- `ErrNotFound`: ErrNotFound indica que a tabela, coluna ou linha solicitada não existe no tenant atual.
- `ErrUniqueViolation`: ErrUniqueViolation indica violação de unicidade em coluna marcada com Unique: true.
- `ErrValidation`: ErrValidation indica falha de validação de schema, tipo de coluna, opção ou entrada inválida.

### Funções

```go
func ApplyMergePatch(target, patch map[string]any) map[string]any
```

- **Parâmetros:** `target map[string]any`, `patch map[string]any`
- **Retornos:** `map[string]any`

ApplyMergePatch aplica o algoritmo JSON Merge Patch (RFC 7396) sobre target com patch.
Chaves cujo valor em patch seja nil são removidas; mapas aninhados são mesclados recursivamente;
arrays e valores escalares substituem o valor anterior. Retorna um novo mapa clonado.

```go
func BuildDialectPushdown(dialect Dialect, q Query) (string, []any, bool)
```

- **Parâmetros:** `dialect Dialect`, `q Query`
- **Retornos:** `string`, `[]any`, `bool`

BuildDialectPushdown constrói uma cláusula SQL parametrizada segura para filtros simples
nos dialetos SQLite, PostgreSQL e MySQL. Retorna ok=false quando a query deve usar apenas o motor Go.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embutido contendo os scripts SQL
de migração do módulo datatables (0001_create_datatables_tables.sql).

```go
func ResolvePath(data map[string]any, path string) (any, bool)
```

- **Parâmetros:** `data map[string]any`, `path string`
- **Retornos:** `any`, `bool`

ResolvePath extrai o valor em data seguindo um caminho dot-notation
(ex.: "customer.address.city", "metrics.score", "items.0.sku").
Se data contiver uma chave literal com ponto (ex.: data["a.b"]), ela tem precedência.

```go
func ValidateQuery(q Query) error
```

- **Parâmetros:** `q Query`
- **Retornos:** `error`

ValidateQuery valida operadores de filtro e parâmetros de paginação.

### Tipos

#### `type AggregateBucket` (struct)

```go
type AggregateBucket struct {
	Group  map[string]any `json:"group,omitempty"`
	Count  int            `json:"count"`
	Value  any            `json:"value,omitempty"`
	Values map[string]any `json:"values"`
}
```

AggregateBucket representa um grupo resultante de uma agregação.

**Campos:**

- `Group` (`map[string]any`) — tag ``json:"group,omitempty"``
- `Count` (`int`) — tag ``json:"count"``
- `Value` (`any`) — tag ``json:"value,omitempty"``
- `Values` (`map[string]any`) — tag ``json:"values"``

#### `type AggregateMetric` (struct)

```go
type AggregateMetric struct {
	// Alias define a chave de saída em Values (padrão: "<op>_<field>" ou "count").
	Alias string `json:"alias,omitempty"`
	// Op é a função de agregação (count, sum, avg, min, max).
	Op AggregateOp `json:"op"`
	// Field é o caminho dot-notation do campo agregado (opcional para count de linhas).
	Field string `json:"field,omitempty"`
}
```

AggregateMetric descreve uma métrica solicitada em uma AggregateQuery.

**Campos:**

- `Alias` (`string`) — tag ``json:"alias,omitempty"``: Alias define a chave de saída em Values (padrão: "<op>_<field>" ou "count").
- `Op` (`AggregateOp`) — tag ``json:"op"``: Op é a função de agregação (count, sum, avg, min, max).
- `Field` (`string`) — tag ``json:"field,omitempty"``: Field é o caminho dot-notation do campo agregado (opcional para count de linhas).

**Métodos:**

```go
func (m AggregateMetric) MetricKey() string
```

- **Retornos:** `string`

MetricKey retorna o identificador efetivo da métrica no mapa de resultados.

#### `type AggregateOp` (named)

```go
type AggregateOp string
```

AggregateOp define as funções de agregação suportadas.

**Métodos:**

```go
func (op AggregateOp) Valid() bool
```

- **Retornos:** `bool`

Valid informa se a operação de agregação é válida.

#### `type AggregateQuery` (struct)

```go
type AggregateQuery struct {
	// Op permite especificar uma agregação simples sem preencher Metrics.
	Op AggregateOp `json:"op,omitempty"`
	// Field acompanha Op em agregações de métrica única.
	Field string `json:"field,omitempty"`
	// Alias opcional para agregação de métrica única.
	Alias string `json:"alias,omitempty"`
	// Metrics permite calcular múltiplas agregações simultâneas sobre os mesmos grupos.
	Metrics []AggregateMetric `json:"metrics,omitempty"`
	// GroupBy lista os campos ou caminhos JSON (dot-notation) usados para agrupar resultados.
	GroupBy []string `json:"group_by,omitempty"`
	// Filter restringe as linhas antes de agregar.
	Filter *Filter `json:"filter,omitempty"`
	// Filters restringe as linhas combinando condições por Logic (padrão AND).
	Filters []Filter `json:"filters,omitempty"`
	// Logic combina Filters ("and" padrão ou "or").
	Logic LogicOp `json:"logic,omitempty"`
	// Search filtra linhas por texto livre antes de agregar.
	Search string `json:"search,omitempty"`
}
```

AggregateQuery define uma consulta analítica com métricas, filtros opcionais e agrupamento GroupBy.

**Campos:**

- `Op` (`AggregateOp`) — tag ``json:"op,omitempty"``: Op permite especificar uma agregação simples sem preencher Metrics.
- `Field` (`string`) — tag ``json:"field,omitempty"``: Field acompanha Op em agregações de métrica única.
- `Alias` (`string`) — tag ``json:"alias,omitempty"``: Alias opcional para agregação de métrica única.
- `Metrics` (`[]AggregateMetric`) — tag ``json:"metrics,omitempty"``: Metrics permite calcular múltiplas agregações simultâneas sobre os mesmos grupos.
- `GroupBy` (`[]string`) — tag ``json:"group_by,omitempty"``: GroupBy lista os campos ou caminhos JSON (dot-notation) usados para agrupar resultados.
- `Filter` (`*Filter`) — tag ``json:"filter,omitempty"``: Filter restringe as linhas antes de agregar.
- `Filters` (`[]Filter`) — tag ``json:"filters,omitempty"``: Filters restringe as linhas combinando condições por Logic (padrão AND).
- `Logic` (`LogicOp`) — tag ``json:"logic,omitempty"``: Logic combina Filters ("and" padrão ou "or").
- `Search` (`string`) — tag ``json:"search,omitempty"``: Search filtra linhas por texto livre antes de agregar.

#### `type AggregateResult` (struct)

```go
type AggregateResult struct {
	TotalRows int               `json:"total_rows"`
	Buckets   []AggregateBucket `json:"buckets"`
}
```

AggregateResult consolida os grupos calculados por Aggregate.

**Campos:**

- `TotalRows` (`int`) — tag ``json:"total_rows"``
- `Buckets` (`[]AggregateBucket`) — tag ``json:"buckets"``

**Construtores:**

```go
func ExecuteAggregate(rows []Row, aq AggregateQuery) (AggregateResult, error)
```

- **Parâmetros:** `rows []Row`, `aq AggregateQuery`
- **Retornos:** `AggregateResult`, `error`

ExecuteAggregate executa agregações (count, sum, avg, min, max) com GroupBy opcional
(incluindo caminhos dot-notation aninhados).

#### `type CSVImportOptions` (struct)

```go
type CSVImportOptions struct {
	// ReadOptions repassa opções ao leitor streaming de infra/csv.
	ReadOptions csv.ReadOptions
	// MatchField quando preenchido realiza UpsertRow pelo campo informado em vez de apenas InsertRow.
	MatchField string
}
```

CSVImportOptions configura a importação de CSV em uma tabela dinâmica.

**Campos:**

- `ReadOptions` (`csv.ReadOptions`): ReadOptions repassa opções ao leitor streaming de infra/csv.
- `MatchField` (`string`): MatchField quando preenchido realiza UpsertRow pelo campo informado em vez de apenas InsertRow.

#### `type CSVImportResult` (struct)

```go
type CSVImportResult struct {
	Report  csv.ImportReport `json:"report"`
	Created int              `json:"created"`
	Updated int              `json:"updated"`
}
```

CSVImportResult resume o resultado da importação CSV em uma tabela dinâmica.

**Campos:**

- `Report` (`csv.ImportReport`) — tag ``json:"report"``
- `Created` (`int`) — tag ``json:"created"``
- `Updated` (`int`) — tag ``json:"updated"``

#### `type Column` (struct)

```go
type Column struct {
	ID              string     `json:"id"`
	TableID         string     `json:"table_id,omitempty"`
	TenantID        string     `json:"tenant_id,omitempty"`
	Key             string     `json:"key"`
	Name            string     `json:"name"`
	Description     string     `json:"description,omitempty"`
	Type            ColumnType `json:"type"`
	Required        bool       `json:"required"`
	Unique          bool       `json:"unique"`
	Options         []string   `json:"options,omitempty"`
	DefaultValue    any        `json:"default_value,omitempty"`
	RelationTableID string     `json:"relation_table_id,omitempty"`
	Position        int        `json:"position"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
```

Column descreve uma coluna tipada de uma tabela dinâmica.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TableID` (`string`) — tag ``json:"table_id,omitempty"``
- `TenantID` (`string`) — tag ``json:"tenant_id,omitempty"``
- `Key` (`string`) — tag ``json:"key"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Type` (`ColumnType`) — tag ``json:"type"``
- `Required` (`bool`) — tag ``json:"required"``
- `Unique` (`bool`) — tag ``json:"unique"``
- `Options` (`[]string`) — tag ``json:"options,omitempty"``
- `DefaultValue` (`any`) — tag ``json:"default_value,omitempty"``
- `RelationTableID` (`string`) — tag ``json:"relation_table_id,omitempty"``
- `Position` (`int`) — tag ``json:"position"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (c Column) Clone() Column
```

- **Retornos:** `Column`

Clone retorna uma cópia profunda de Column.

#### `type ColumnType` (named)

```go
type ColumnType string
```

ColumnType identifica o tipo de dado de uma coluna no modo estruturado.

**Métodos:**

```go
func (ct ColumnType) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o tipo de coluna pertence ao conjunto suportado.

#### `type Dialect` (named)

```go
type Dialect string
```

Dialect identifica o dialeto SQL para pushdown opcional de consultas no SQLStore.

**Métodos:**

```go
func (d Dialect) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o dialeto é reconhecido.

#### `type DialectQueryableStore` (interface)

```go
type DialectQueryableStore interface {
	QueryRowsWithDialect(ctx context.Context, tenantID, tableID string, q Query, dialect Dialect) (QueryResult, error)
}
```

DialectQueryableStore é uma extensão opcional implementada por stores capazes
de acelerar consultas simples via pushdown nativo de dialeto SQL com fallback seguro.

**Métodos da interface:**

- `QueryRowsWithDialect` (`func(ctx context.Context, tenantID, tableID string, q Query, dialect Dialect) (QueryResult, error)`)

#### `type Filter` (struct)

```go
type Filter struct {
	// Field é o nome da coluna ou caminho dot-notation (ex.: "status", "customer.address.city").
	Field string `json:"field,omitempty"`
	// Op é o operador de comparação quando Field está definido.
	Op FilterOp `json:"op,omitempty"`
	// Value é o operando esperado para operadores binários ou listas (OpIn/OpNotIn).
	Value any `json:"value,omitempty"`

	// Logic define como subfiltros em Filters são combinados ("and" por padrão, ou "or").
	Logic LogicOp `json:"logic,omitempty"`
	// Filters permite aninhar grupos compostos AND/OR.
	Filters []Filter `json:"filters,omitempty"`
}
```

Filter representa uma condição individual ou um grupo composto (AND/OR) sobre caminhos dot-notation.

**Campos:**

- `Field` (`string`) — tag ``json:"field,omitempty"``: Field é o nome da coluna ou caminho dot-notation (ex.: "status", "customer.address.city").
- `Op` (`FilterOp`) — tag ``json:"op,omitempty"``: Op é o operador de comparação quando Field está definido.
- `Value` (`any`) — tag ``json:"value,omitempty"``: Value é o operando esperado para operadores binários ou listas (OpIn/OpNotIn).
- `Logic` (`LogicOp`) — tag ``json:"logic,omitempty"``: Logic define como subfiltros em Filters são combinados ("and" por padrão, ou "or").
- `Filters` (`[]Filter`) — tag ``json:"filters,omitempty"``: Filters permite aninhar grupos compostos AND/OR.

#### `type FilterOp` (named)

```go
type FilterOp string
```

FilterOp define os operadores de filtragem suportados pelo motor de query.

**Métodos:**

```go
func (op FilterOp) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o operador de filtro é suportado.

#### `type LogicOp` (named)

```go
type LogicOp string
```

LogicOp define o combinador booleano de um grupo de filtros.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu     sync.RWMutex
	tables map[string]map[string]Table          // tenantID -> tableID -> Table
	rows   map[string]map[string]map[string]Row // tenantID -> tableID -> rowID -> Row
	order  map[string]map[string][]string       // tenantID -> tableID -> []rowID (ordem de inserção)
}
```

MemoryStore é uma implementação thread-safe em memória de Store para testes e execução local.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria um MemoryStore vazio pronto para uso concorrente.

**Métodos:**

```go
func (m *MemoryStore) CreateTable(_ context.Context, table Table) error
```

- **Parâmetros:** `_ context.Context`, `table Table`
- **Retornos:** `error`

```go
func (m *MemoryStore) DeleteRow(_ context.Context, tenantID, tableID, rowID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tableID string`, `rowID string`
- **Retornos:** `error`

```go
func (m *MemoryStore) DeleteTable(_ context.Context, tenantID, tableID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tableID string`
- **Retornos:** `error`

```go
func (m *MemoryStore) GetRow(_ context.Context, tenantID, tableID, rowID string) (Row, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tableID string`, `rowID string`
- **Retornos:** `Row`, `error`

```go
func (m *MemoryStore) GetTable(_ context.Context, tenantID, tableID string) (Table, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tableID string`
- **Retornos:** `Table`, `error`

```go
func (m *MemoryStore) GetTableBySlug(_ context.Context, tenantID, slug string) (Table, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `slug string`
- **Retornos:** `Table`, `error`

```go
func (m *MemoryStore) InsertRow(_ context.Context, row Row) error
```

- **Parâmetros:** `_ context.Context`, `row Row`
- **Retornos:** `error`

```go
func (m *MemoryStore) ListRows(_ context.Context, tenantID, tableID string) ([]Row, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tableID string`
- **Retornos:** `[]Row`, `error`

```go
func (m *MemoryStore) ListTables(_ context.Context, tenantID string) ([]Table, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Table`, `error`

```go
func (m *MemoryStore) UpdateRow(_ context.Context, row Row) error
```

- **Parâmetros:** `_ context.Context`, `row Row`
- **Retornos:** `error`

```go
func (m *MemoryStore) UpdateTable(_ context.Context, table Table) error
```

- **Parâmetros:** `_ context.Context`, `table Table`
- **Retornos:** `error`

#### `type Query` (struct)

```go
type Query struct {
	// Filter aplica uma árvore opcional de condições (simples ou composta).
	Filter *Filter `json:"filter,omitempty"`
	// Filters aplica uma lista de condições combinadas por Logic (padrão AND).
	Filters []Filter `json:"filters,omitempty"`
	// Logic combina os elementos de Filters ("and" padrão ou "or").
	Logic LogicOp `json:"logic,omitempty"`
	// Search executa busca textual case-insensitive em todos os valores escalares da linha.
	Search string `json:"search,omitempty"`
	// Sort define a ordenação multi-campo (suporta dot-notation e campos de sistema created_at/updated_at/id).
	Sort []SortField `json:"sort,omitempty"`
	// Limit limita a quantidade de linhas retornadas (0 = todas as correspondentes).
	Limit int `json:"limit,omitempty"`
	// Offset desloca a janela de paginação.
	Offset int `json:"offset,omitempty"`
}
```

Query define os parâmetros de consulta, filtragem, busca, ordenação e paginação de linhas.

**Campos:**

- `Filter` (`*Filter`) — tag ``json:"filter,omitempty"``: Filter aplica uma árvore opcional de condições (simples ou composta).
- `Filters` (`[]Filter`) — tag ``json:"filters,omitempty"``: Filters aplica uma lista de condições combinadas por Logic (padrão AND).
- `Logic` (`LogicOp`) — tag ``json:"logic,omitempty"``: Logic combina os elementos de Filters ("and" padrão ou "or").
- `Search` (`string`) — tag ``json:"search,omitempty"``: Search executa busca textual case-insensitive em todos os valores escalares da linha.
- `Sort` (`[]SortField`) — tag ``json:"sort,omitempty"``: Sort define a ordenação multi-campo (suporta dot-notation e campos de sistema created_at/updated_at/id).
- `Limit` (`int`) — tag ``json:"limit,omitempty"``: Limit limita a quantidade de linhas retornadas (0 = todas as correspondentes).
- `Offset` (`int`) — tag ``json:"offset,omitempty"``: Offset desloca a janela de paginação.

#### `type QueryResult` (struct)

```go
type QueryResult struct {
	Rows   []Row `json:"rows"`
	Total  int   `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}
```

QueryResult contém a página de linhas resultante e o total antes da paginação.

**Campos:**

- `Rows` (`[]Row`) — tag ``json:"rows"``
- `Total` (`int`) — tag ``json:"total"``
- `Limit` (`int`) — tag ``json:"limit"``
- `Offset` (`int`) — tag ``json:"offset"``

**Construtores:**

```go
func ExecuteQuery(rows []Row, q Query) (QueryResult, error)
```

- **Parâmetros:** `rows []Row`, `q Query`
- **Retornos:** `QueryResult`, `error`

ExecuteQuery executa filtragem composta (AND/OR), busca textual, ordenação multi-campo
e paginação sobre um conjunto de linhas em memória.

#### `type Row` (struct)

```go
type Row struct {
	ID        string         `json:"id"`
	TenantID  string         `json:"tenant_id"`
	TableID   string         `json:"table_id"`
	Data      map[string]any `json:"data"`
	CreatedBy string         `json:"created_by,omitempty"`
	UpdatedBy string         `json:"updated_by,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}
```

Row representa um registro armazenado em uma tabela dinâmica ou coleção JSON.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `TableID` (`string`) — tag ``json:"table_id"``
- `Data` (`map[string]any`) — tag ``json:"data"``
- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``
- `UpdatedBy` (`string`) — tag ``json:"updated_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (r Row) Clone() Row
```

- **Retornos:** `Row`

Clone retorna uma cópia profunda de Row.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
	dialect  Dialect
}
```

SQLStore implementa Store e DialectQueryableStore sobre *sql.DB (zero CGO).

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore cria um SQLStore a partir de um *sql.DB existente.

**Métodos:**

```go
func (s *SQLStore) CreateTable(ctx context.Context, table Table) error
```

- **Parâmetros:** `ctx context.Context`, `table Table`
- **Retornos:** `error`

```go
func (s *SQLStore) DeleteRow(ctx context.Context, tenantID, tableID, rowID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tableID string`, `rowID string`
- **Retornos:** `error`

```go
func (s *SQLStore) DeleteTable(ctx context.Context, tenantID, tableID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tableID string`
- **Retornos:** `error`

```go
func (s *SQLStore) GetRow(ctx context.Context, tenantID, tableID, rowID string) (Row, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tableID string`, `rowID string`
- **Retornos:** `Row`, `error`

```go
func (s *SQLStore) GetTable(ctx context.Context, tenantID, tableID string) (Table, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tableID string`
- **Retornos:** `Table`, `error`

```go
func (s *SQLStore) GetTableBySlug(ctx context.Context, tenantID, slug string) (Table, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `slug string`
- **Retornos:** `Table`, `error`

```go
func (s *SQLStore) InsertRow(ctx context.Context, row Row) error
```

- **Parâmetros:** `ctx context.Context`, `row Row`
- **Retornos:** `error`

```go
func (s *SQLStore) ListRows(ctx context.Context, tenantID, tableID string) ([]Row, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tableID string`
- **Retornos:** `[]Row`, `error`

```go
func (s *SQLStore) ListTables(ctx context.Context, tenantID string) ([]Table, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Table`, `error`

```go
func (s *SQLStore) QueryRowsWithDialect(ctx context.Context, tenantID, tableID string, q Query, dialect Dialect) (QueryResult, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tableID string`, `q Query`, `dialect Dialect`
- **Retornos:** `QueryResult`, `error`

QueryRowsWithDialect tenta acelerar filtros simples com SQL nativo do dialeto selecionado
(DialectSQLite, DialectPostgres, DialectMySQL) e faz fallback automático para o motor
Go universal (ListRows + ExecuteQuery) quando o filtro usa operadores não pusháveis ou o driver não suporta a função JSON.

```go
func (s *SQLStore) UpdateRow(ctx context.Context, row Row) error
```

- **Parâmetros:** `ctx context.Context`, `row Row`
- **Retornos:** `error`

```go
func (s *SQLStore) UpdateTable(ctx context.Context, table Table) error
```

- **Parâmetros:** `ctx context.Context`, `table Table`
- **Retornos:** `error`

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLStore)
```

SQLStoreOption configura o comportamento de SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLStoreOption
```

- **Retornos:** `SQLStoreOption`

WithPostgresPlaceholders reescreve placeholders "?" para "$1, $2, ..."
para compatibilidade com PostgreSQL e drivers compatíveis.

```go
func WithStoreDialect(d Dialect) SQLStoreOption
```

- **Parâmetros:** `d Dialect`
- **Retornos:** `SQLStoreOption`

WithStoreDialect define o dialeto padrão do SQLStore para pushdown SQL opcional.

#### `type Service` (struct)

```go
type Service struct {
	store   Store
	bus     *events.Bus
	clock   func() time.Time
	dialect Dialect

	seq atomic.Uint64
	mu  sync.Mutex // serializa mutações de schema e verificações de unicidade/upsert concorrentes
}
```

Service orquestra tabelas dinâmicas (ModeStructured e ModeDocument) com isolamento
multi-tenant fail-closed via core/tenant, rastreamento de ator via core/identity
e publicação de eventos via runtime/events.

**Construtores:**

```go
func NewService(store Store, opts ...ServiceOption) *Service
```

- **Parâmetros:** `store Store`, `opts ...ServiceOption`
- **Retornos:** `*Service`

NewService cria um novo Service sobre o Store informado.

**Métodos:**

```go
func (s *Service) AddColumn(ctx context.Context, tableID string, col Column) (Table, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `col Column`
- **Retornos:** `Table`, `error`

AddColumn adiciona uma nova coluna ao vivo a uma tabela existente.
Caso a coluna possua DefaultValue e já existam linhas sem o campo, preenche o valor padrão nas linhas existentes.
Caso a coluna seja Required sem DefaultValue e já existam linhas na tabela, retorna ErrValidation.

```go
func (s *Service) Aggregate(ctx context.Context, tableID string, aq AggregateQuery) (AggregateResult, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `aq AggregateQuery`
- **Retornos:** `AggregateResult`, `error`

Aggregate calcula métricas (count, sum, avg, min, max) com filtros e GroupBy (inclusive por caminhos JSON).

```go
func (s *Service) CreateTable(ctx context.Context, input Table) (Table, error)
```

- **Parâmetros:** `ctx context.Context`, `input Table`
- **Retornos:** `Table`, `error`

CreateTable cria uma nova tabela dinâmica (ModeStructured ou ModeDocument) no tenant do contexto.

```go
func (s *Service) DeleteRow(ctx context.Context, tableID, rowID string) error
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `rowID string`
- **Retornos:** `error`

DeleteRow remove uma linha pelo ID e emite datatables.row.deleted.

```go
func (s *Service) DeleteRows(ctx context.Context, tableID string, filter Filter) (int, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `filter Filter`
- **Retornos:** `int`, `error`

DeleteRows remove todas as linhas da tabela que satisfazem o filtro informado e retorna a quantidade excluída.

```go
func (s *Service) DeleteTable(ctx context.Context, tableID string) error
```

- **Parâmetros:** `ctx context.Context`, `tableID string`
- **Retornos:** `error`

DeleteTable exclui a tabela e todas as suas linhas no tenant atual.

```go
func (s *Service) Dialect() Dialect
```

- **Retornos:** `Dialect`

Dialect retorna o dialeto SQL configurado no serviço.

```go
func (s *Service) ExportCSV(ctx context.Context, tableID string, w io.Writer, q Query, opts ...csv.WriteOptions) error
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `w io.Writer`, `q Query`, `opts ...csv.WriteOptions`
- **Retornos:** `error`

ExportCSV exporta as linhas consultadas da tabela em formato CSV usando infra/csv,
com proteção anti CSV Formula Injection ativada por padrão (SanitizeFormulas: true).

```go
func (s *Service) ExportJSON(ctx context.Context, tableID string, w io.Writer, q Query) error
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `w io.Writer`, `q Query`
- **Retornos:** `error`

ExportJSON exporta as linhas consultadas da tabela como um array JSON de objetos Row.Data
(com indentação legível), pronto para consumo por agentes, backups ou pipelines.

```go
func (s *Service) ExportTableJSONSchema(ctx context.Context, tableID string) (map[string]any, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`
- **Retornos:** `map[string]any`, `error`

ExportTableJSONSchema gera um JSON Schema Draft 2020-12 completo da tabela,
permitindo que agentes de IA (StructuredOutput / Tool Calling) entendam tipos,
opções permitidas, campos obrigatórios e descrições de cada coluna em tempo real.

```go
func (s *Service) GetRow(ctx context.Context, tableID, rowID string) (Row, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `rowID string`
- **Retornos:** `Row`, `error`

GetRow busca uma linha pelo seu ID dentro da tabela do tenant atual.

```go
func (s *Service) GetTable(ctx context.Context, tableID string) (Table, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`
- **Retornos:** `Table`, `error`

GetTable retorna uma tabela dinâmica pelo ID no tenant do contexto.

```go
func (s *Service) GetTableBySlug(ctx context.Context, slug string) (Table, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `Table`, `error`

GetTableBySlug retorna uma tabela dinâmica pelo Slug no tenant do contexto.

```go
func (s *Service) ImportCSV(ctx context.Context, tableID string, r io.Reader, opts ...CSVImportOptions) (CSVImportResult, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `r io.Reader`, `opts ...CSVImportOptions`
- **Retornos:** `CSVImportResult`, `error`

ImportCSV importa linhas de um stream CSV para a tabela informada usando infra/csv.
No ModeStructured converte os textos para os tipos das colunas (integer, number, money_cents,
boolean, date, datetime, select, multi_select, email, url, json, relation) e valida unicidade.
No ModeDocument importa cada coluna do cabeçalho como chave no documento JSON.

```go
func (s *Service) InferColumns(ctx context.Context, tableID string) ([]Column, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`
- **Retornos:** `[]Column`, `error`

InferColumns inspeciona os documentos existentes na tabela e sugere um conjunto
de colunas estruturadas tipadas (útil para inspecionar coleções ModeDocument ou promovê-las).

```go
func (s *Service) InsertRow(ctx context.Context, tableID string, data map[string]any) (Row, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `data map[string]any`
- **Retornos:** `Row`, `error`

InsertRow valida e insere uma nova linha na tabela.

```go
func (s *Service) InsertRows(ctx context.Context, tableID string, batch []map[string]any) ([]Row, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `batch []map[string]any`
- **Retornos:** `[]Row`, `error`

InsertRows valida e insere um lote atômico de linhas na tabela.
Se qualquer linha do lote violar validação ou unicidade (incluindo duplicatas dentro do próprio lote),
nenhuma linha é persistida.

```go
func (s *Service) ListTables(ctx context.Context) ([]Table, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Table`, `error`

ListTables lista todas as tabelas dinâmicas do tenant atual ordenadas por criação.

```go
func (s *Service) PatchRow(ctx context.Context, tableID, rowID string, patch map[string]any) (Row, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `rowID string`, `patch map[string]any`
- **Retornos:** `Row`, `error`

PatchRow aplica JSON Merge Patch (RFC 7396) sobre os dados atuais da linha e valida o documento resultante.

```go
func (s *Service) QueryRows(ctx context.Context, tableID string, q Query) (QueryResult, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `q Query`
- **Retornos:** `QueryResult`, `error`

QueryRows consulta linhas aplicando filtros compostos (AND/OR), dot-notation, busca textual,
ordenação multi-campo e paginação. Quando um dialeto SQL está ativo (WithDialect) e o Store
implementa DialectQueryableStore, aplica pushdown SQL com fallback automático para o motor Go.

```go
func (s *Service) RemoveColumn(ctx context.Context, tableID, columnKey string) (Table, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `columnKey string`
- **Retornos:** `Table`, `error`

RemoveColumn remove uma coluna existente (por Key ou ID) da tabela.

```go
func (s *Service) ReorderColumns(ctx context.Context, tableID string, keys []string) (Table, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `keys []string`
- **Retornos:** `Table`, `error`

ReorderColumns redefine a ordem das colunas da tabela conforme a lista de chaves (ou IDs) informada.

```go
func (s *Service) UpdateColumn(ctx context.Context, tableID, columnKey string, updated Column) (Table, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `columnKey string`, `updated Column`
- **Retornos:** `Table`, `error`

UpdateColumn atualiza metadados, opções, obrigatoriedade ou tipo de uma coluna existente (identificada por columnKey).

```go
func (s *Service) UpdateRow(ctx context.Context, tableID, rowID string, data map[string]any) (Row, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `rowID string`, `data map[string]any`
- **Retornos:** `Row`, `error`

UpdateRow substitui integralmente os dados de uma linha existente, aplicando validação e unicidade.

```go
func (s *Service) UpsertRow(ctx context.Context, tableID, matchField string, data map[string]any) (UpsertResult, error)
```

- **Parâmetros:** `ctx context.Context`, `tableID string`, `matchField string`, `data map[string]any`
- **Retornos:** `UpsertResult`, `error`

UpsertRow localiza uma linha pelo campo ou caminho dot-notation matchField;
se já existir, mescla via JSON Merge Patch e atualiza; caso contrário, insere uma nova linha.

#### `type ServiceOption` (named)

```go
type ServiceOption func(*Service)
```

ServiceOption configura o comportamento de Service.

**Construtores:**

```go
func WithClock(fn func() time.Time) ServiceOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `ServiceOption`

WithClock substitui o relógio UTC usado para carimbar CreatedAt e UpdatedAt.

```go
func WithDialect(d Dialect) ServiceOption
```

- **Parâmetros:** `d Dialect`
- **Retornos:** `ServiceOption`

WithDialect define o dialeto SQL usado para pushdown opcional em SQLStore,
preservando fallback automático para o motor Go universal.

```go
func WithEventBus(bus *events.Bus) ServiceOption
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `ServiceOption`

WithEventBus conecta um barramento runtime/events.Bus para publicação de eventos
de ciclo de vida de tabelas, colunas e linhas.

#### `type SortDirection` (named)

```go
type SortDirection string
```

SortDirection indica a direção de ordenação ("asc" ou "desc").

#### `type SortField` (struct)

```go
type SortField struct {
	Field string        `json:"field"`
	Desc  bool          `json:"desc,omitempty"`
	Dir   SortDirection `json:"dir,omitempty"`
}
```

SortField define um critério de ordenação por campo ou caminho dot-notation.

**Campos:**

- `Field` (`string`) — tag ``json:"field"``
- `Desc` (`bool`) — tag ``json:"desc,omitempty"``
- `Dir` (`SortDirection`) — tag ``json:"dir,omitempty"``

**Métodos:**

```go
func (sf SortField) IsDesc() bool
```

- **Retornos:** `bool`

IsDesc informa se a ordenação do campo é decrescente.

#### `type Store` (interface)

```go
type Store interface {
	CreateTable(ctx context.Context, table Table) error
	GetTable(ctx context.Context, tenantID, tableID string) (Table, error)
	GetTableBySlug(ctx context.Context, tenantID, slug string) (Table, error)
	ListTables(ctx context.Context, tenantID string) ([]Table, error)
	UpdateTable(ctx context.Context, table Table) error
	DeleteTable(ctx context.Context, tenantID, tableID string) error

	InsertRow(ctx context.Context, row Row) error
	GetRow(ctx context.Context, tenantID, tableID, rowID string) (Row, error)
	UpdateRow(ctx context.Context, row Row) error
	DeleteRow(ctx context.Context, tenantID, tableID, rowID string) error
	ListRows(ctx context.Context, tenantID, tableID string) ([]Row, error)
}
```

Store define o contrato de persistência multi-tenant para tabelas, colunas e linhas.

**Métodos da interface:**

- `CreateTable` (`func(ctx context.Context, table Table) error`)
- `GetTable` (`func(ctx context.Context, tenantID, tableID string) (Table, error)`)
- `GetTableBySlug` (`func(ctx context.Context, tenantID, slug string) (Table, error)`)
- `ListTables` (`func(ctx context.Context, tenantID string) ([]Table, error)`)
- `UpdateTable` (`func(ctx context.Context, table Table) error`)
- `DeleteTable` (`func(ctx context.Context, tenantID, tableID string) error`)
- `InsertRow` (`func(ctx context.Context, row Row) error`)
- `GetRow` (`func(ctx context.Context, tenantID, tableID, rowID string) (Row, error)`)
- `UpdateRow` (`func(ctx context.Context, row Row) error`)
- `DeleteRow` (`func(ctx context.Context, tenantID, tableID, rowID string) error`)
- `ListRows` (`func(ctx context.Context, tenantID, tableID string) ([]Row, error)`)

#### `type Table` (struct)

```go
type Table struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenant_id"`
	Slug        string         `json:"slug"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Mode        TableMode      `json:"mode"`
	Columns     []Column       `json:"columns,omitempty"`
	JSONSchema  map[string]any `json:"json_schema,omitempty"`
	CreatedBy   string         `json:"created_by,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}
```

Table representa a definição de uma tabela dinâmica ou coleção JSON de um tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Mode` (`TableMode`) — tag ``json:"mode"``
- `Columns` (`[]Column`) — tag ``json:"columns,omitempty"``
- `JSONSchema` (`map[string]any`) — tag ``json:"json_schema,omitempty"``
- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (t Table) Clone() Table
```

- **Retornos:** `Table`

Clone retorna uma cópia profunda de Table.

#### `type TableMode` (named)

```go
type TableMode string
```

TableMode define o modo operacional de uma tabela dinâmica.

**Métodos:**

```go
func (m TableMode) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o modo de tabela é suportado.

#### `type UpsertResult` (struct)

```go
type UpsertResult struct {
	Row     Row  `json:"row"`
	Created bool `json:"created"`
}
```

UpsertResult informa a linha resultante e se ela foi criada (Created=true) ou atualizada.

**Campos:**

- `Row` (`Row`) — tag ``json:"row"``
- `Created` (`bool`) — tag ``json:"created"``

