# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/customfields`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 18 tipo(s), 9 função(ões), 37 método(s), 5 constante(s), 6 variável(is)

## Pacote `customfields`

```go
import "github.com/promovaweb/go-sdk/modules/customfields"
```

Package customfields implements multi-tenant fail-closed polymorphic custom
field definitions, strict value validation, uniqueness enforcement, public vs
internal field projection, compound entity querying (AND/OR), JSON Schema
Draft 2020-12 export, and multi-database persistence (MemoryStore and
CGO-free SQLStore with embedded SQL migrations).

### Constantes

- `EventDefinitionArchived` = `"customfields.definition.archived"`: Domain event topics published on runtime/events when WithEventBus is configured.
- `EventDefinitionCreated` = `"customfields.definition.created"`: Domain event topics published on runtime/events when WithEventBus is configured.
- `EventDefinitionUpdated` = `"customfields.definition.updated"`: Domain event topics published on runtime/events when WithEventBus is configured.
- `EventValuesDeleted` = `"customfields.values.deleted"`: Domain event topics published on runtime/events when WithEventBus is configured.
- `EventValuesUpdated` = `"customfields.values.updated"`: Domain event topics published on runtime/events when WithEventBus is configured.

### Variáveis e Erros

- `ErrAlreadyExists`: Sentinel errors returned by Service and Store operations.
- `ErrNilDB`: Sentinel errors returned by Service and Store operations.
- `ErrNotFound`: Sentinel errors returned by Service and Store operations.
- `ErrReadOnly`: Sentinel errors returned by Service and Store operations.
- `ErrUniqueViolation`: Sentinel errors returned by Service and Store operations.
- `ErrValidation`: Sentinel errors returned by Service and Store operations.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns the embedded SQL migration filesystem for the customfields module.

```go
func ValidateEntityType(entityType string) error
```

- **Parâmetros:** `entityType string`
- **Retornos:** `error`

ValidateEntityType checks that entityType is a valid normalized entity identifier.

```go
func ValidateSlugKey(key string) error
```

- **Parâmetros:** `key string`
- **Retornos:** `error`

ValidateSlugKey checks that key is a valid lowercase snake_case identifier.

### Tipos

#### `type CreateDefinitionInput` (struct)

```go
type CreateDefinitionInput struct {
	ID           string          `json:"id,omitempty"`
	EntityType   string          `json:"entity_type"`
	Key          string          `json:"key"`
	Label        string          `json:"label"`
	Description  string          `json:"description,omitempty"`
	Group        string          `json:"group,omitempty"`
	Position     int             `json:"position"`
	Type         FieldType       `json:"type"`
	Validation   ValidationRules `json:"validation"`
	DefaultValue any             `json:"default_value,omitempty"`
	Searchable   bool            `json:"searchable"`
	ReadOnly     bool            `json:"read_only"`
	InternalOnly bool            `json:"internal_only"`
	Active       *bool           `json:"active,omitempty"`
}
```

CreateDefinitionInput contains parameters to create a new FieldDefinition.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``
- `EntityType` (`string`) — tag ``json:"entity_type"``
- `Key` (`string`) — tag ``json:"key"``
- `Label` (`string`) — tag ``json:"label"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Group` (`string`) — tag ``json:"group,omitempty"``
- `Position` (`int`) — tag ``json:"position"``
- `Type` (`FieldType`) — tag ``json:"type"``
- `Validation` (`ValidationRules`) — tag ``json:"validation"``
- `DefaultValue` (`any`) — tag ``json:"default_value,omitempty"``
- `Searchable` (`bool`) — tag ``json:"searchable"``
- `ReadOnly` (`bool`) — tag ``json:"read_only"``
- `InternalOnly` (`bool`) — tag ``json:"internal_only"``
- `Active` (`*bool`) — tag ``json:"active,omitempty"``

#### `type FieldDefinition` (struct)

```go
type FieldDefinition struct {
	ID           string          `json:"id"`
	TenantID     string          `json:"tenant_id"`
	EntityType   string          `json:"entity_type"`
	Key          string          `json:"key"`
	Label        string          `json:"label"`
	Description  string          `json:"description,omitempty"`
	Group        string          `json:"group,omitempty"`
	Position     int             `json:"position"`
	Type         FieldType       `json:"type"`
	Validation   ValidationRules `json:"validation"`
	DefaultValue any             `json:"default_value,omitempty"`
	Searchable   bool            `json:"searchable"`
	ReadOnly     bool            `json:"read_only"`
	InternalOnly bool            `json:"internal_only"`
	Active       bool            `json:"active"`
	ArchivedAt   *time.Time      `json:"archived_at,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}
```

FieldDefinition defines a typed custom field attached to an EntityType within a tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `EntityType` (`string`) — tag ``json:"entity_type"``
- `Key` (`string`) — tag ``json:"key"``
- `Label` (`string`) — tag ``json:"label"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Group` (`string`) — tag ``json:"group,omitempty"``
- `Position` (`int`) — tag ``json:"position"``
- `Type` (`FieldType`) — tag ``json:"type"``
- `Validation` (`ValidationRules`) — tag ``json:"validation"``
- `DefaultValue` (`any`) — tag ``json:"default_value,omitempty"``
- `Searchable` (`bool`) — tag ``json:"searchable"``
- `ReadOnly` (`bool`) — tag ``json:"read_only"``
- `InternalOnly` (`bool`) — tag ``json:"internal_only"``
- `Active` (`bool`) — tag ``json:"active"``
- `ArchivedAt` (`*time.Time`) — tag ``json:"archived_at,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type FieldType` (named)

```go
type FieldType string
```

FieldType enumerates supported custom field data types.

**Métodos:**

```go
func (t FieldType) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether t is a recognized FieldType.

#### `type FieldValue` (struct)

```go
type FieldValue struct {
	TenantID    string    `json:"tenant_id"`
	EntityType  string    `json:"entity_type"`
	EntityID    string    `json:"entity_id"`
	FieldKey    string    `json:"field_key"`
	FieldType   FieldType `json:"field_type"`
	Value       any       `json:"value"`
	ValueText   *string   `json:"value_text,omitempty"`
	ValueNumber *float64  `json:"value_number,omitempty"`
	ValueInt    *int64    `json:"value_int,omitempty"`
	ValueBool   *bool     `json:"value_bool,omitempty"`
	ValueJSON   string    `json:"value_json"`
	UpdatedBy   string    `json:"updated_by,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}
```

FieldValue represents a persisted custom field value for a specific entity instance.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `EntityType` (`string`) — tag ``json:"entity_type"``
- `EntityID` (`string`) — tag ``json:"entity_id"``
- `FieldKey` (`string`) — tag ``json:"field_key"``
- `FieldType` (`FieldType`) — tag ``json:"field_type"``
- `Value` (`any`) — tag ``json:"value"``
- `ValueText` (`*string`) — tag ``json:"value_text,omitempty"``
- `ValueNumber` (`*float64`) — tag ``json:"value_number,omitempty"``
- `ValueInt` (`*int64`) — tag ``json:"value_int,omitempty"``
- `ValueBool` (`*bool`) — tag ``json:"value_bool,omitempty"``
- `ValueJSON` (`string`) — tag ``json:"value_json"``
- `UpdatedBy` (`string`) — tag ``json:"updated_by,omitempty"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type FilterClause` (struct)

```go
type FilterClause struct {
	FieldKey string   `json:"field_key"`
	Op       FilterOp `json:"op"`
	Value    any      `json:"value,omitempty"`
}
```

FilterClause specifies a single predicate over a custom field key.

**Campos:**

- `FieldKey` (`string`) — tag ``json:"field_key"``
- `Op` (`FilterOp`) — tag ``json:"op"``
- `Value` (`any`) — tag ``json:"value,omitempty"``

#### `type FilterLogic` (named)

```go
type FilterLogic string
```

FilterLogic defines how multiple FilterClauses are combined.

#### `type FilterOp` (named)

```go
type FilterOp string
```

FilterOp enumerates comparison operators supported in QueryFilter clauses.

**Métodos:**

```go
func (op FilterOp) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether op is a supported FilterOp.

#### `type ListDefinitionsFilter` (struct)

```go
type ListDefinitionsFilter struct {
	EntityType      string `json:"entity_type,omitempty"`
	Group           string `json:"group,omitempty"`
	IncludeInactive bool   `json:"include_inactive,omitempty"`
	IncludeArchived bool   `json:"include_archived,omitempty"`
	InternalOnly    *bool  `json:"internal_only,omitempty"`
}
```

ListDefinitionsFilter filters FieldDefinitions within a tenant.

**Campos:**

- `EntityType` (`string`) — tag ``json:"entity_type,omitempty"``
- `Group` (`string`) — tag ``json:"group,omitempty"``
- `IncludeInactive` (`bool`) — tag ``json:"include_inactive,omitempty"``
- `IncludeArchived` (`bool`) — tag ``json:"include_archived,omitempty"``
- `InternalOnly` (`*bool`) — tag ``json:"internal_only,omitempty"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu     sync.RWMutex
	defs   map[string]map[string]FieldDefinition                  // tenantID -> defID -> FieldDefinition
	values map[string]map[string]map[string]map[string]FieldValue // tenantID -> entityType -> entityID -> fieldKey -> FieldValue
}
```

MemoryStore is a thread-safe in-memory implementation of Store.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore constructs an empty thread-safe MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) CheckUniqueValue(_ context.Context, tenantID, entityType, fieldKey, valueJSON, excludeEntityID string) (bool, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `entityType string`, `fieldKey string`, `valueJSON string`, `excludeEntityID string`
- **Retornos:** `bool`, `error`

CheckUniqueValue reports whether another entity already holds valueJSON for (tenantID, entityType, fieldKey).

```go
func (m *MemoryStore) CreateDefinition(_ context.Context, def FieldDefinition) error
```

- **Parâmetros:** `_ context.Context`, `def FieldDefinition`
- **Retornos:** `error`

CreateDefinition stores a new FieldDefinition within its tenant partition.

```go
func (m *MemoryStore) DeleteEntityValues(_ context.Context, tenantID, entityType, entityID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `entityType string`, `entityID string`
- **Retornos:** `error`

DeleteEntityValues removes all stored FieldValues for an entity.

```go
func (m *MemoryStore) FindEntityIDs(_ context.Context, tenantID, entityType string, filter QueryFilter) ([]string, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `entityType string`, `filter QueryFilter`
- **Retornos:** `[]string`, `error`

FindEntityIDs evaluates QueryFilter across entities with stored custom field values in (tenantID, entityType).

```go
func (m *MemoryStore) GetDefinition(_ context.Context, tenantID, id string) (FieldDefinition, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `FieldDefinition`, `error`

GetDefinition retrieves a FieldDefinition by tenantID and definition ID.

```go
func (m *MemoryStore) GetDefinitionByKey(_ context.Context, tenantID, entityType, key string) (FieldDefinition, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `entityType string`, `key string`
- **Retornos:** `FieldDefinition`, `error`

GetDefinitionByKey retrieves a FieldDefinition by (tenantID, entityType, key).

```go
func (m *MemoryStore) GetEntityValues(_ context.Context, tenantID, entityType, entityID string) ([]FieldValue, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `entityType string`, `entityID string`
- **Retornos:** `[]FieldValue`, `error`

GetEntityValues returns all stored FieldValues for (tenantID, entityType, entityID).

```go
func (m *MemoryStore) ListDefinitions(_ context.Context, tenantID string, filter ListDefinitionsFilter) ([]FieldDefinition, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ListDefinitionsFilter`
- **Retornos:** `[]FieldDefinition`, `error`

ListDefinitions returns definitions matching filter ordered by Position ascending, then Key ascending.

```go
func (m *MemoryStore) ReplaceValues(_ context.Context, tenantID, entityType, entityID string, values []FieldValue) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `entityType string`, `entityID string`, `values []FieldValue`
- **Retornos:** `error`

ReplaceValues replaces all stored field values for an entity atomically.

```go
func (m *MemoryStore) UpdateDefinition(_ context.Context, def FieldDefinition) error
```

- **Parâmetros:** `_ context.Context`, `def FieldDefinition`
- **Retornos:** `error`

UpdateDefinition updates an existing FieldDefinition within its tenant partition.

```go
func (m *MemoryStore) UpsertValues(_ context.Context, tenantID, entityType, entityID string, values []FieldValue, deleteKeys []string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `entityType string`, `entityID string`, `values []FieldValue`, `deleteKeys []string`
- **Retornos:** `error`

UpsertValues writes or deletes a subset of field values for an entity atomically.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for CreatedAt, UpdatedAt, and ArchivedAt timestamps.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches a runtime/events bus for publishing definition and value lifecycle events.

#### `type QueryFilter` (struct)

```go
type QueryFilter struct {
	Logic   FilterLogic    `json:"logic,omitempty"`
	Clauses []FilterClause `json:"clauses"`
	Limit   int            `json:"limit,omitempty"`
	Offset  int            `json:"offset,omitempty"`
}
```

QueryFilter combines multiple FilterClauses with AND/OR logic and pagination.

**Campos:**

- `Logic` (`FilterLogic`) — tag ``json:"logic,omitempty"``
- `Clauses` (`[]FilterClause`) — tag ``json:"clauses"``
- `Limit` (`int`) — tag ``json:"limit,omitempty"``
- `Offset` (`int`) — tag ``json:"offset,omitempty"``

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore persists polymorphic custom field definitions and values in any
database/sql compatible engine without CGO.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore wrapping db.

**Métodos:**

```go
func (s *SQLStore) CheckUniqueValue(ctx context.Context, tenantID, entityType, fieldKey, valueJSON, excludeEntityID string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `fieldKey string`, `valueJSON string`, `excludeEntityID string`
- **Retornos:** `bool`, `error`

CheckUniqueValue checks whether another entity already holds valueJSON for (tenantID, entityType, fieldKey).

```go
func (s *SQLStore) CreateDefinition(ctx context.Context, def FieldDefinition) error
```

- **Parâmetros:** `ctx context.Context`, `def FieldDefinition`
- **Retornos:** `error`

CreateDefinition inserts a FieldDefinition into custom_field_definitions.

```go
func (s *SQLStore) DeleteEntityValues(ctx context.Context, tenantID, entityType, entityID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `entityID string`
- **Retornos:** `error`

DeleteEntityValues removes all stored FieldValues for (tenantID, entityType, entityID).

```go
func (s *SQLStore) FindEntityIDs(ctx context.Context, tenantID, entityType string, filter QueryFilter) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `filter QueryFilter`
- **Retornos:** `[]string`, `error`

FindEntityIDs queries custom_field_values using compound AND/OR predicates with pagination.

```go
func (s *SQLStore) GetDefinition(ctx context.Context, tenantID, id string) (FieldDefinition, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `FieldDefinition`, `error`

GetDefinition retrieves a FieldDefinition by tenantID and definition ID.

```go
func (s *SQLStore) GetDefinitionByKey(ctx context.Context, tenantID, entityType, key string) (FieldDefinition, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `key string`
- **Retornos:** `FieldDefinition`, `error`

GetDefinitionByKey retrieves a FieldDefinition by (tenantID, entityType, key).

```go
func (s *SQLStore) GetEntityValues(ctx context.Context, tenantID, entityType, entityID string) ([]FieldValue, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `entityID string`
- **Retornos:** `[]FieldValue`, `error`

GetEntityValues retrieves all stored FieldValues for (tenantID, entityType, entityID).

```go
func (s *SQLStore) ListDefinitions(ctx context.Context, tenantID string, filter ListDefinitionsFilter) ([]FieldDefinition, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ListDefinitionsFilter`
- **Retornos:** `[]FieldDefinition`, `error`

ListDefinitions returns definitions matching filter within tenantID.

```go
func (s *SQLStore) ReplaceValues(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `entityID string`, `values []FieldValue`
- **Retornos:** `error`

ReplaceValues deletes existing entity values and inserts the replacement set.

```go
func (s *SQLStore) UpdateDefinition(ctx context.Context, def FieldDefinition) error
```

- **Parâmetros:** `ctx context.Context`, `def FieldDefinition`
- **Retornos:** `error`

UpdateDefinition updates mutable properties of an existing FieldDefinition.

```go
func (s *SQLStore) UpsertValues(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue, deleteKeys []string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `entityType string`, `entityID string`, `values []FieldValue`, `deleteKeys []string`
- **Retornos:** `error`

UpsertValues updates or deletes a subset of field values for an entity.

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLStore)
```

SQLStoreOption configures a SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLStoreOption
```

- **Retornos:** `SQLStoreOption`

WithPostgresPlaceholders switches SQL parameter placeholders from ? (SQLite/MySQL/D1)
to $1, $2, ... (PostgreSQL).

#### `type SelectOption` (struct)

```go
type SelectOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Color string `json:"color,omitempty"`
}
```

SelectOption represents an allowed choice in select or multi_select fields.

**Campos:**

- `Value` (`string`) — tag ``json:"value"``
- `Label` (`string`) — tag ``json:"label"``
- `Color` (`string`) — tag ``json:"color,omitempty"``

#### `type Service` (struct)

```go
type Service struct {
	store   Store
	bus     *events.Bus
	clock   func() time.Time
	writeMu sync.Mutex
}
```

Service manages polymorphic custom field definitions, strict value validation,
uniqueness enforcement, public vs internal value projection, compound entity
queries, and JSON Schema Draft 2020-12 export with fail-closed multi-tenant isolation.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService constructs a Service backed by store (defaults to NewMemoryStore if nil).

**Métodos:**

```go
func (s *Service) ArchiveDefinition(ctx context.Context, id string) (FieldDefinition, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `FieldDefinition`, `error`

ArchiveDefinition soft-archives a FieldDefinition, deactivating it from active validation and schema export.

```go
func (s *Service) CreateDefinition(ctx context.Context, input CreateDefinitionInput) (FieldDefinition, error)
```

- **Parâmetros:** `ctx context.Context`, `input CreateDefinitionInput`
- **Retornos:** `FieldDefinition`, `error`

CreateDefinition validates and creates a new FieldDefinition in the current tenant.

```go
func (s *Service) DeleteByEntity(ctx context.Context, entityType, entityID string) error
```

- **Parâmetros:** `ctx context.Context`, `entityType string`, `entityID string`
- **Retornos:** `error`

DeleteByEntity deletes all custom field values associated with (entityType, entityID) in the current tenant.

```go
func (s *Service) ExportJSONSchema(ctx context.Context, entityType string) (map[string]any, error)
```

- **Parâmetros:** `ctx context.Context`, `entityType string`
- **Retornos:** `map[string]any`, `error`

ExportJSONSchema generates a JSON Schema Draft 2020-12 object for all active definitions of entityType
within the current tenant, ready for front-end form validation and ai/agents tool schemas.

```go
func (s *Service) ExportPublicJSONSchema(ctx context.Context, entityType string) (map[string]any, error)
```

- **Parâmetros:** `ctx context.Context`, `entityType string`
- **Retornos:** `map[string]any`, `error`

ExportPublicJSONSchema generates a JSON Schema Draft 2020-12 object omitting InternalOnly fields.

```go
func (s *Service) FindEntityIDs(ctx context.Context, entityType string, filter QueryFilter) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `entityType string`, `filter QueryFilter`
- **Retornos:** `[]string`, `error`

FindEntityIDs queries entity IDs of entityType matching compound AND/OR clauses over custom field values.

```go
func (s *Service) GetDefinition(ctx context.Context, id string) (FieldDefinition, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `FieldDefinition`, `error`

GetDefinition retrieves a single FieldDefinition by ID in the current tenant.

```go
func (s *Service) GetPublicValues(ctx context.Context, entityType, entityID string) (map[string]any, error)
```

- **Parâmetros:** `ctx context.Context`, `entityType string`, `entityID string`
- **Retornos:** `map[string]any`, `error`

GetPublicValues returns active custom field values for an entity while omitting fields marked InternalOnly.

```go
func (s *Service) GetValues(ctx context.Context, entityType, entityID string) (map[string]any, error)
```

- **Parâmetros:** `ctx context.Context`, `entityType string`, `entityID string`
- **Retornos:** `map[string]any`, `error`

GetValues returns all active custom field values (including InternalOnly fields) for an entity.

```go
func (s *Service) ListDefinitions(ctx context.Context, filter ListDefinitionsFilter) ([]FieldDefinition, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListDefinitionsFilter`
- **Retornos:** `[]FieldDefinition`, `error`

ListDefinitions lists FieldDefinitions in the current tenant according to filter.

```go
func (s *Service) PatchValues(ctx context.Context, entityType, entityID string, patch map[string]any) (map[string]any, error)
```

- **Parâmetros:** `ctx context.Context`, `entityType string`, `entityID string`, `patch map[string]any`
- **Retornos:** `map[string]any`, `error`

PatchValues partially updates custom field values for an entity, preserving untouched keys.
Passing nil for a non-required key clears its stored value; passing nil for a Required key returns ErrValidation.

```go
func (s *Service) SetValues(ctx context.Context, entityType, entityID string, values map[string]any) (map[string]any, error)
```

- **Parâmetros:** `ctx context.Context`, `entityType string`, `entityID string`, `values map[string]any`
- **Retornos:** `map[string]any`, `error`

SetValues validates and replaces the full set of custom field values for an entity against all active definitions.
Default values are automatically applied for omitted fields when configured,Required constraints are checked across all active definitions,
ReadOnly fields reject changes once initialized (or reject initial writes unless matching DefaultValue),
and Unique constraints are enforced within (tenant_id, entity_type, field_key).

```go
func (s *Service) UpdateDefinition(ctx context.Context, id string, input UpdateDefinitionInput) (FieldDefinition, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `input UpdateDefinitionInput`
- **Retornos:** `FieldDefinition`, `error`

UpdateDefinition updates mutable attributes of an existing FieldDefinition.

#### `type Store` (interface)

```go
type Store interface {
	CreateDefinition(ctx context.Context, def FieldDefinition) error
	UpdateDefinition(ctx context.Context, def FieldDefinition) error
	GetDefinition(ctx context.Context, tenantID, id string) (FieldDefinition, error)
	GetDefinitionByKey(ctx context.Context, tenantID, entityType, key string) (FieldDefinition, error)
	ListDefinitions(ctx context.Context, tenantID string, filter ListDefinitionsFilter) ([]FieldDefinition, error)

	UpsertValues(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue, deleteKeys []string) error
	ReplaceValues(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue) error
	GetEntityValues(ctx context.Context, tenantID, entityType, entityID string) ([]FieldValue, error)
	DeleteEntityValues(ctx context.Context, tenantID, entityType, entityID string) error
	CheckUniqueValue(ctx context.Context, tenantID, entityType, fieldKey, valueJSON, excludeEntityID string) (bool, error)
	FindEntityIDs(ctx context.Context, tenantID, entityType string, filter QueryFilter) ([]string, error)
}
```

Store defines the persistence contract for polymorphic custom field definitions and values.
Every method is scoped by tenantID to enforce multi-tenant isolation.

**Métodos da interface:**

- `CreateDefinition` (`func(ctx context.Context, def FieldDefinition) error`)
- `UpdateDefinition` (`func(ctx context.Context, def FieldDefinition) error`)
- `GetDefinition` (`func(ctx context.Context, tenantID, id string) (FieldDefinition, error)`)
- `GetDefinitionByKey` (`func(ctx context.Context, tenantID, entityType, key string) (FieldDefinition, error)`)
- `ListDefinitions` (`func(ctx context.Context, tenantID string, filter ListDefinitionsFilter) ([]FieldDefinition, error)`)
- `UpsertValues` (`func(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue, deleteKeys []string) error`)
- `ReplaceValues` (`func(ctx context.Context, tenantID, entityType, entityID string, values []FieldValue) error`)
- `GetEntityValues` (`func(ctx context.Context, tenantID, entityType, entityID string) ([]FieldValue, error)`)
- `DeleteEntityValues` (`func(ctx context.Context, tenantID, entityType, entityID string) error`)
- `CheckUniqueValue` (`func(ctx context.Context, tenantID, entityType, fieldKey, valueJSON, excludeEntityID string) (bool, error)`)
- `FindEntityIDs` (`func(ctx context.Context, tenantID, entityType string, filter QueryFilter) ([]string, error)`)

#### `type UpdateDefinitionInput` (struct)

```go
type UpdateDefinitionInput struct {
	Label              *string          `json:"label,omitempty"`
	Description        *string          `json:"description,omitempty"`
	Group              *string          `json:"group,omitempty"`
	Position           *int             `json:"position,omitempty"`
	Validation         *ValidationRules `json:"validation,omitempty"`
	DefaultValue       any              `json:"default_value,omitempty"`
	UpdateDefaultValue bool             `json:"update_default_value,omitempty"`
	Searchable         *bool            `json:"searchable,omitempty"`
	ReadOnly           *bool            `json:"read_only,omitempty"`
	InternalOnly       *bool            `json:"internal_only,omitempty"`
	Active             *bool            `json:"active,omitempty"`
}
```

UpdateDefinitionInput specifies mutable properties of an existing FieldDefinition.

**Campos:**

- `Label` (`*string`) — tag ``json:"label,omitempty"``
- `Description` (`*string`) — tag ``json:"description,omitempty"``
- `Group` (`*string`) — tag ``json:"group,omitempty"``
- `Position` (`*int`) — tag ``json:"position,omitempty"``
- `Validation` (`*ValidationRules`) — tag ``json:"validation,omitempty"``
- `DefaultValue` (`any`) — tag ``json:"default_value,omitempty"``
- `UpdateDefaultValue` (`bool`) — tag ``json:"update_default_value,omitempty"``
- `Searchable` (`*bool`) — tag ``json:"searchable,omitempty"``
- `ReadOnly` (`*bool`) — tag ``json:"read_only,omitempty"``
- `InternalOnly` (`*bool`) — tag ``json:"internal_only,omitempty"``
- `Active` (`*bool`) — tag ``json:"active,omitempty"``

#### `type ValidationRules` (struct)

```go
type ValidationRules struct {
	Required           bool           `json:"required,omitempty"`
	Unique             bool           `json:"unique,omitempty"`
	Min                *float64       `json:"min,omitempty"`
	Max                *float64       `json:"max,omitempty"`
	MinLen             int            `json:"min_len,omitempty"`
	MaxLen             int            `json:"max_len,omitempty"`
	Regex              string         `json:"regex,omitempty"`
	Options            []SelectOption `json:"options,omitempty"`
	RelationEntityType string         `json:"relation_entity_type,omitempty"`
}
```

ValidationRules defines declarative constraints applied to a FieldDefinition.

**Campos:**

- `Required` (`bool`) — tag ``json:"required,omitempty"``
- `Unique` (`bool`) — tag ``json:"unique,omitempty"``
- `Min` (`*float64`) — tag ``json:"min,omitempty"``
- `Max` (`*float64`) — tag ``json:"max,omitempty"``
- `MinLen` (`int`) — tag ``json:"min_len,omitempty"``
- `MaxLen` (`int`) — tag ``json:"max_len,omitempty"``
- `Regex` (`string`) — tag ``json:"regex,omitempty"``
- `Options` (`[]SelectOption`) — tag ``json:"options,omitempty"``
- `RelationEntityType` (`string`) — tag ``json:"relation_entity_type,omitempty"``

