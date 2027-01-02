# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/kanban`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 19 tipo(s), 8 função(ões), 36 método(s), 2 constante(s), 5 variável(is)

## Pacote `kanban`

```go
import "github.com/promovaweb/go-sdk/modules/kanban"
```

Package kanban provides a multi-tenant Kanban domain module with ordered
columns, WIP limits, and atomic card movement.

### Constantes

- `BoardKindDeals` = `"deals"`: BoardKindDeals identifies a sales/deals pipeline board.
- `BoardKindTasks` = `"tasks"`: BoardKindTasks identifies a general tasks board.

### Variáveis e Erros

- `ErrBoardMismatch`: ErrBoardMismatch indicates that the target column does not belong to the same board as the card.
- `ErrInvalidInput`: ErrInvalidInput indicates that one or more input fields are missing or invalid.
- `ErrNilDB`: ErrNilDB is returned when NewSQLStore is called with a nil *sql.DB.
- `ErrNotFound`: ErrNotFound indicates that the requested board, column, or card does not exist in the tenant.
- `ErrWIPLimitReached`: ErrWIPLimitReached indicates that the target column has reached its work-in-progress limit.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

### Tipos

#### `type AddColumnInput` (struct)

```go
type AddColumnInput struct {
	BoardID     string
	Name        string
	Position    int
	WIPLimit    int
	Probability int
	StageKind   StageKind
}
```

AddColumnInput defines the fields required to add a column to a board.
Position < 0 appends the column to the end of the board.

**Campos:**

- `BoardID` (`string`)
- `Name` (`string`)
- `Position` (`int`)
- `WIPLimit` (`int`)
- `Probability` (`int`)
- `StageKind` (`StageKind`)

#### `type Board` (struct)

```go
type Board struct {
	ID          string
	TenantID    string
	Name        string
	Description string
	Currency    string
	Kind        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
```

Board represents a Kanban board scoped to a single tenant.

**Campos:**

- `ID` (`string`)
- `TenantID` (`string`)
- `Name` (`string`)
- `Description` (`string`)
- `Currency` (`string`)
- `Kind` (`string`)
- `CreatedAt` (`time.Time`)
- `UpdatedAt` (`time.Time`)

#### `type BoardSummary` (struct)

```go
type BoardSummary struct {
	BoardID            string
	Currency           string
	CardCount          int
	TotalValueCents    int64
	WeightedValueCents int64
	WonCount           int
	WonValueCents      int64
	LostCount          int
	LostValueCents     int64
	Columns            []ColumnSummary
}
```

BoardSummary aggregates deal counts, totals, and weighted forecast (in cents) for a board.

**Campos:**

- `BoardID` (`string`)
- `Currency` (`string`)
- `CardCount` (`int`)
- `TotalValueCents` (`int64`)
- `WeightedValueCents` (`int64`)
- `WonCount` (`int`)
- `WonValueCents` (`int64`)
- `LostCount` (`int`)
- `LostValueCents` (`int64`)
- `Columns` (`[]ColumnSummary`)

#### `type BoardView` (struct)

```go
type BoardView struct {
	Board   Board
	Columns []ColumnWithCards
}
```

BoardView is the read model of a board with all its ordered columns and cards.

**Campos:**

- `Board` (`Board`)
- `Columns` (`[]ColumnWithCards`)

#### `type Card` (struct)

```go
type Card struct {
	ID          string
	TenantID    string
	BoardID     string
	ColumnID    string
	Title       string
	Description string
	Position    int
	OwnerID     string
	AssigneeID  string
	AssigneeIDs []string
	ValueCents  int64
	Currency    string
	ContactID   string
	Labels      []string
	Tags        []string
	Priority    string
	DueAt       *time.Time
	LostReason  string
	ClosedAt    *time.Time
	Metadata    map[string]string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
```

Card represents a work item or deal placed in a column of a Kanban board.

**Campos:**

- `ID` (`string`)
- `TenantID` (`string`)
- `BoardID` (`string`)
- `ColumnID` (`string`)
- `Title` (`string`)
- `Description` (`string`)
- `Position` (`int`)
- `OwnerID` (`string`)
- `AssigneeID` (`string`)
- `AssigneeIDs` (`[]string`)
- `ValueCents` (`int64`)
- `Currency` (`string`)
- `ContactID` (`string`)
- `Labels` (`[]string`)
- `Tags` (`[]string`)
- `Priority` (`string`)
- `DueAt` (`*time.Time`)
- `LostReason` (`string`)
- `ClosedAt` (`*time.Time`)
- `Metadata` (`map[string]string`)
- `CreatedAt` (`time.Time`)
- `UpdatedAt` (`time.Time`)

#### `type CardFilter` (struct)

```go
type CardFilter struct {
	OwnerID    string
	AssigneeID string
	ContactID  string
	ColumnID   string
	Tag        string
	Query      string
}
```

CardFilter defines criteria for filtering cards within a board.

**Campos:**

- `OwnerID` (`string`)
- `AssigneeID` (`string`)
- `ContactID` (`string`)
- `ColumnID` (`string`)
- `Tag` (`string`)
- `Query` (`string`)

#### `type Column` (struct)

```go
type Column struct {
	ID          string
	TenantID    string
	BoardID     string
	Name        string
	Position    int
	WIPLimit    int
	Probability int
	StageKind   StageKind
}
```

Column represents an ordered column inside a Kanban board.
A WIPLimit of 0 means unlimited cards.

**Campos:**

- `ID` (`string`)
- `TenantID` (`string`)
- `BoardID` (`string`)
- `Name` (`string`)
- `Position` (`int`)
- `WIPLimit` (`int`)
- `Probability` (`int`)
- `StageKind` (`StageKind`)

#### `type ColumnSummary` (struct)

```go
type ColumnSummary struct {
	ColumnID           string
	Name               string
	StageKind          StageKind
	Probability        int
	CardCount          int
	TotalValueCents    int64
	WeightedValueCents int64
}
```

ColumnSummary aggregates deal counts and monetary values (in cents) for a single column.

**Campos:**

- `ColumnID` (`string`)
- `Name` (`string`)
- `StageKind` (`StageKind`)
- `Probability` (`int`)
- `CardCount` (`int`)
- `TotalValueCents` (`int64`)
- `WeightedValueCents` (`int64`)

#### `type ColumnWithCards` (struct)

```go
type ColumnWithCards struct {
	Column
	Cards []Card
}
```

ColumnWithCards pairs a column with its cards ordered by Position.

**Campos:**

- `Column` (`Column`)
- `Cards` (`[]Card`)

#### `type CreateBoardInput` (struct)

```go
type CreateBoardInput struct {
	Name        string
	Description string
	Currency    string
	Kind        string
}
```

CreateBoardInput defines the fields required to create a new board.

**Campos:**

- `Name` (`string`)
- `Description` (`string`)
- `Currency` (`string`)
- `Kind` (`string`)

#### `type CreateCardInput` (struct)

```go
type CreateCardInput struct {
	BoardID     string
	ColumnID    string
	Title       string
	Description string
	OwnerID     string
	AssigneeID  string
	AssigneeIDs []string
	ValueCents  int64
	Currency    string
	ContactID   string
	Labels      []string
	Tags        []string
	Priority    string
	DueAt       *time.Time
	LostReason  string
	ClosedAt    *time.Time
	Metadata    map[string]string
}
```

CreateCardInput defines the fields required to create a new card in a column.

**Campos:**

- `BoardID` (`string`)
- `ColumnID` (`string`)
- `Title` (`string`)
- `Description` (`string`)
- `OwnerID` (`string`)
- `AssigneeID` (`string`)
- `AssigneeIDs` (`[]string`)
- `ValueCents` (`int64`)
- `Currency` (`string`)
- `ContactID` (`string`)
- `Labels` (`[]string`)
- `Tags` (`[]string`)
- `Priority` (`string`)
- `DueAt` (`*time.Time`)
- `LostReason` (`string`)
- `ClosedAt` (`*time.Time`)
- `Metadata` (`map[string]string`)

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantData
}
```

MemoryStore is a thread-safe, in-memory implementation of Store isolated by TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an empty thread-safe MemoryStore.

**Métodos:**

```go
func (s *MemoryStore) CreateBoard(_ context.Context, board Board) error
```

- **Parâmetros:** `_ context.Context`, `board Board`
- **Retornos:** `error`

```go
func (s *MemoryStore) CreateCard(_ context.Context, card Card) (Card, error)
```

- **Parâmetros:** `_ context.Context`, `card Card`
- **Retornos:** `Card`, `error`

```go
func (s *MemoryStore) CreateColumn(_ context.Context, col Column) (Column, error)
```

- **Parâmetros:** `_ context.Context`, `col Column`
- **Retornos:** `Column`, `error`

```go
func (s *MemoryStore) DeleteCard(_ context.Context, tenantID, cardID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `cardID string`
- **Retornos:** `error`

```go
func (s *MemoryStore) GetBoard(_ context.Context, tenantID, boardID string) (Board, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `boardID string`
- **Retornos:** `Board`, `error`

```go
func (s *MemoryStore) GetCard(_ context.Context, tenantID, cardID string) (Card, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `cardID string`
- **Retornos:** `Card`, `error`

```go
func (s *MemoryStore) GetColumn(_ context.Context, tenantID, columnID string) (Column, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `columnID string`
- **Retornos:** `Column`, `error`

```go
func (s *MemoryStore) ListBoards(_ context.Context, tenantID string) ([]Board, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Board`, `error`

```go
func (s *MemoryStore) ListCards(_ context.Context, tenantID, boardID string) ([]Card, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `boardID string`
- **Retornos:** `[]Card`, `error`

```go
func (s *MemoryStore) ListColumns(_ context.Context, tenantID, boardID string) ([]Column, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `boardID string`
- **Retornos:** `[]Column`, `error`

```go
func (s *MemoryStore) MoveCard(_ context.Context, tenantID, cardID, targetColumnID string, targetPosition int, updatedAt time.Time) (Card, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `cardID string`, `targetColumnID string`, `targetPosition int`, `updatedAt time.Time`
- **Retornos:** `Card`, `error`

```go
func (s *MemoryStore) UpdateCard(_ context.Context, card Card) (Card, error)
```

- **Parâmetros:** `_ context.Context`, `card Card`
- **Retornos:** `Card`, `error`

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service instance.

**Construtores:**

```go
func WithActorMetadata() Option
```

- **Retornos:** `Option`

WithActorMetadata records the authenticated identity.Actor ID in card metadata
("created_by" / "updated_by") when an actor is present in context.

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for CreatedAt and UpdatedAt timestamps.

```go
func WithIDGenerator(gen func(prefix string) string) Option
```

- **Parâmetros:** `gen func(prefix string) string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator used for boards, columns, and cards.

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
func (s *SQLStore) CreateBoard(ctx context.Context, board Board) error
```

- **Parâmetros:** `ctx context.Context`, `board Board`
- **Retornos:** `error`

CreateBoard inserts a board into the database.

```go
func (s *SQLStore) CreateCard(ctx context.Context, card Card) (Card, error)
```

- **Parâmetros:** `ctx context.Context`, `card Card`
- **Retornos:** `Card`, `error`

CreateCard validates board/column ownership and WIP limit, then inserts the card at the end of its column.

```go
func (s *SQLStore) CreateColumn(ctx context.Context, col Column) (Column, error)
```

- **Parâmetros:** `ctx context.Context`, `col Column`
- **Retornos:** `Column`, `error`

CreateColumn inserts a column into a board and reindexes column positions atomically.

```go
func (s *SQLStore) DeleteCard(ctx context.Context, tenantID, cardID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `cardID string`
- **Retornos:** `error`

DeleteCard removes a card and reindexes remaining cards in its column.

```go
func (s *SQLStore) GetBoard(ctx context.Context, tenantID, boardID string) (Board, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `boardID string`
- **Retornos:** `Board`, `error`

GetBoard retrieves a board by ID within tenantID.

```go
func (s *SQLStore) GetCard(ctx context.Context, tenantID, cardID string) (Card, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `cardID string`
- **Retornos:** `Card`, `error`

GetCard retrieves a card by ID within tenantID.

```go
func (s *SQLStore) GetColumn(ctx context.Context, tenantID, columnID string) (Column, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `columnID string`
- **Retornos:** `Column`, `error`

GetColumn retrieves a column by ID within tenantID.

```go
func (s *SQLStore) ListBoards(ctx context.Context, tenantID string) ([]Board, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Board`, `error`

ListBoards returns all boards belonging to tenantID ordered by CreatedAt then ID.

```go
func (s *SQLStore) ListCards(ctx context.Context, tenantID, boardID string) ([]Card, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `boardID string`
- **Retornos:** `[]Card`, `error`

ListCards returns all cards for boardID within tenantID ordered by ColumnID, Position, and ID.

```go
func (s *SQLStore) ListColumns(ctx context.Context, tenantID, boardID string) ([]Column, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `boardID string`
- **Retornos:** `[]Column`, `error`

ListColumns returns all columns for boardID within tenantID ordered by Position then ID.

```go
func (s *SQLStore) MoveCard(ctx context.Context, tenantID, cardID, targetColumnID string, targetPosition int, updatedAt time.Time) (Card, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `cardID string`, `targetColumnID string`, `targetPosition int`, `updatedAt time.Time`
- **Retornos:** `Card`, `error`

MoveCard atomically moves a card to targetColumnID at targetPosition.

```go
func (s *SQLStore) UpdateCard(ctx context.Context, card Card) (Card, error)
```

- **Parâmetros:** `ctx context.Context`, `card Card`
- **Retornos:** `Card`, `error`

UpdateCard updates mutable fields of a card while preserving BoardID, ColumnID, Position, and CreatedAt.

#### `type Service` (struct)

```go
type Service struct {
	store         Store
	clock         func() time.Time
	idGen         func(prefix string) string
	actorMetadata bool
}
```

Service orchestrates Kanban operations with fail-closed tenant enforcement.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new Kanban Service backed by store.
If store is nil, an in-memory MemoryStore is used.

**Métodos:**

```go
func (s *Service) AddColumn(ctx context.Context, input AddColumnInput) (Column, error)
```

- **Parâmetros:** `ctx context.Context`, `input AddColumnInput`
- **Retornos:** `Column`, `error`

AddColumn adds an ordered column to an existing board in the tenant.

```go
func (s *Service) CreateBoard(ctx context.Context, input CreateBoardInput) (Board, error)
```

- **Parâmetros:** `ctx context.Context`, `input CreateBoardInput`
- **Retornos:** `Board`, `error`

CreateBoard creates a new Kanban board for the tenant in ctx.

```go
func (s *Service) CreateCard(ctx context.Context, input CreateCardInput) (Card, error)
```

- **Parâmetros:** `ctx context.Context`, `input CreateCardInput`
- **Retornos:** `Card`, `error`

CreateCard creates a card inside a column, respecting the column's WIP limit.

```go
func (s *Service) DeleteCard(ctx context.Context, cardID string) error
```

- **Parâmetros:** `ctx context.Context`, `cardID string`
- **Retornos:** `error`

DeleteCard deletes a card and reindexes remaining cards in its column.

```go
func (s *Service) FilterCards(ctx context.Context, boardID string, filter CardFilter) ([]*Card, error)
```

- **Parâmetros:** `ctx context.Context`, `boardID string`, `filter CardFilter`
- **Retornos:** `[]*Card`, `error`

FilterCards returns all cards in boardID matching the non-empty criteria in filter.

```go
func (s *Service) GetBoardSummary(ctx context.Context, boardID string) (*BoardSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `boardID string`
- **Retornos:** `*BoardSummary`, `error`

GetBoardSummary computes card counts, total value, and weighted forecast (in int64 cents)
per column and across the entire board, including won value and lost count.

```go
func (s *Service) GetBoardView(ctx context.Context, boardID string) (BoardView, error)
```

- **Parâmetros:** `ctx context.Context`, `boardID string`
- **Retornos:** `BoardView`, `error`

GetBoardView returns the board with all its columns and cards sorted by Position.

```go
func (s *Service) ListBoards(ctx context.Context) ([]*Board, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]*Board`, `error`

ListBoards returns all boards belonging to the tenant in ctx.

```go
func (s *Service) MarkLost(ctx context.Context, cardID, reason string) (*Card, error)
```

- **Parâmetros:** `ctx context.Context`, `cardID string`, `reason string`
- **Retornos:** `*Card`, `error`

MarkLost marks a card/deal as lost with the given reason, sets ClosedAt, and moves it
to the board's StageLost column if one exists.

```go
func (s *Service) MarkWon(ctx context.Context, cardID string) (*Card, error)
```

- **Parâmetros:** `ctx context.Context`, `cardID string`
- **Retornos:** `*Card`, `error`

MarkWon marks a card/deal as won, sets ClosedAt, clears LostReason, and moves it
to the board's StageWon column if one exists.

```go
func (s *Service) MoveCard(ctx context.Context, cardID, targetColumnID string, targetPosition int) (Card, error)
```

- **Parâmetros:** `ctx context.Context`, `cardID string`, `targetColumnID string`, `targetPosition int`
- **Retornos:** `Card`, `error`

MoveCard moves a card to targetColumnID at targetPosition.
It validates tenant and board ownership, enforces the target column's WIPLimit
(returning ErrWIPLimitReached when full), and reindexes positions consistently.

```go
func (s *Service) UpdateCard(ctx context.Context, cardID string, input UpdateCardInput) (Card, error)
```

- **Parâmetros:** `ctx context.Context`, `cardID string`, `input UpdateCardInput`
- **Retornos:** `Card`, `error`

UpdateCard updates mutable attributes of an existing card in the tenant.

#### `type StageKind` (named)

```go
type StageKind string
```

StageKind classifies the pipeline stage of a Kanban column.

#### `type Store` (interface)

```go
type Store interface {
	CreateBoard(ctx context.Context, board Board) error
	GetBoard(ctx context.Context, tenantID, boardID string) (Board, error)
	ListBoards(ctx context.Context, tenantID string) ([]Board, error)

	CreateColumn(ctx context.Context, col Column) (Column, error)
	GetColumn(ctx context.Context, tenantID, columnID string) (Column, error)
	ListColumns(ctx context.Context, tenantID, boardID string) ([]Column, error)

	CreateCard(ctx context.Context, card Card) (Card, error)
	GetCard(ctx context.Context, tenantID, cardID string) (Card, error)
	UpdateCard(ctx context.Context, card Card) (Card, error)
	DeleteCard(ctx context.Context, tenantID, cardID string) error
	ListCards(ctx context.Context, tenantID, boardID string) ([]Card, error)

	// MoveCard atomically moves a card to targetColumnID at targetPosition,
	// enforcing board ownership, tenant isolation, WIP limits, and consistent
	// position reindexing.
	MoveCard(ctx context.Context, tenantID, cardID, targetColumnID string, targetPosition int, updatedAt time.Time) (Card, error)
}
```

Store defines the persistence contract for the kanban module.
All operations must enforce strict isolation by tenantID.

**Métodos da interface:**

- `CreateBoard` (`func(ctx context.Context, board Board) error`)
- `GetBoard` (`func(ctx context.Context, tenantID, boardID string) (Board, error)`)
- `ListBoards` (`func(ctx context.Context, tenantID string) ([]Board, error)`)
- `CreateColumn` (`func(ctx context.Context, col Column) (Column, error)`)
- `GetColumn` (`func(ctx context.Context, tenantID, columnID string) (Column, error)`)
- `ListColumns` (`func(ctx context.Context, tenantID, boardID string) ([]Column, error)`)
- `CreateCard` (`func(ctx context.Context, card Card) (Card, error)`)
- `GetCard` (`func(ctx context.Context, tenantID, cardID string) (Card, error)`)
- `UpdateCard` (`func(ctx context.Context, card Card) (Card, error)`)
- `DeleteCard` (`func(ctx context.Context, tenantID, cardID string) error`)
- `ListCards` (`func(ctx context.Context, tenantID, boardID string) ([]Card, error)`)
- `MoveCard` (`func(ctx context.Context, tenantID, cardID, targetColumnID string, targetPosition int, updatedAt time.Time) (Card, error)`): MoveCard atomically moves a card to targetColumnID at targetPosition,

#### `type UpdateCardInput` (struct)

```go
type UpdateCardInput struct {
	Title       string
	Description string
	OwnerID     string
	AssigneeID  string
	AssigneeIDs []string
	ValueCents  int64
	Currency    string
	ContactID   string
	Labels      []string
	Tags        []string
	Priority    string
	DueAt       *time.Time
	LostReason  string
	ClosedAt    *time.Time
	Metadata    map[string]string
}
```

UpdateCardInput defines the mutable fields of a card.

**Campos:**

- `Title` (`string`)
- `Description` (`string`)
- `OwnerID` (`string`)
- `AssigneeID` (`string`)
- `AssigneeIDs` (`[]string`)
- `ValueCents` (`int64`)
- `Currency` (`string`)
- `ContactID` (`string`)
- `Labels` (`[]string`)
- `Tags` (`[]string`)
- `Priority` (`string`)
- `DueAt` (`*time.Time`)
- `LostReason` (`string`)
- `ClosedAt` (`*time.Time`)
- `Metadata` (`map[string]string`)

