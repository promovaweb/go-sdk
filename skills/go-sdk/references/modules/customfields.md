# Referência: `modules/customfields`

Módulo isolado `github.com/promovaweb/go-sdk/modules/customfields` (pacote `customfields`, Go `1.27`, zero CGO) para campos personalizados polimórficos, tipados e validados em qualquer entidade do sistema, com isolamento multi-tenant *fail-closed*, busca composta (`AND`/`OR`), exportação JSON Schema Draft 2020-12 e `SQLStore` multi-banco.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/customfields
```

- `github.com/promovaweb/go-sdk/core/identity v0.40.0`
- `github.com/promovaweb/go-sdk/core/tenant v0.40.0`
- `github.com/promovaweb/go-sdk/runtime/events v0.40.0`

## Tipos Principais

- **`FieldType` (15 tipos):** `text`, `textarea`, `integer`, `number`, `money_cents` (`int64` centavos), `boolean`, `date` (`YYYY-MM-DD`), `datetime` (`RFC3339`), `select`, `multi_select`, `email`, `url`, `phone`, `json`, `relation`.
- **`SelectOption`:** `Value`, `Label`, `Color`.
- **`ValidationRules`:** `Required`, `Unique`, `Min *float64`, `Max *float64`, `MinLen`, `MaxLen`, `Regex`, `Options []SelectOption`, `RelationEntityType`.
- **`FieldDefinition`:** `ID`, `TenantID`, `EntityType`, `Key` (slug `^[a-z][a-z0-9_]{0,63}$`), `Label`, `Description`, `Group`, `Position`, `Type`, `Validation`, `DefaultValue`, `Searchable`, `ReadOnly`, `InternalOnly`, `Active`, `ArchivedAt`, `CreatedAt`, `UpdatedAt`.
- **Filtro e Busca:** `FilterOp` (`eq`, `neq`, `gt`, `gte`, `lt`, `lte`, `contains`, `in`, `is_null`, `not_null`), `FilterClause{FieldKey, Op, Value}`, `QueryFilter{Logic, Clauses, Limit, Offset}` (`LogicAnd` / `LogicOr`).
- **Erros sentinela:** `ErrNotFound`, `ErrAlreadyExists`, `ErrValidation`, `ErrUniqueViolation`, `ErrReadOnly`, `ErrNilDB` (além de `tenant.ErrMissingTenant`).

## Exemplo Rápido

```go
ctx := tenant.MustWithTenant(context.Background(), "acme")
svc := customfields.NewService(
	customfields.NewMemoryStore(),
	customfields.WithEventBus(bus),
	customfields.WithClock(time.Now),
)

_, err := svc.CreateDefinition(ctx, customfields.CreateDefinitionInput{
	EntityType: "lead",
	Key:        "receita_anual_cents",
	Label:      "Receita Anual",
	Group:      "qualificacao",
	Position:   1,
	Type:       customfields.FieldTypeMoneyCents,
	Validation: customfields.ValidationRules{Required: true},
})

// Gravação validada (SetValues substitui/valida todos os obrigatórios; PatchValues atualiza parcial)
_, err = svc.SetValues(ctx, "lead", "lead_1", map[string]any{
	"receita_anual_cents": int64(50000000),
})

// Leitura completa vs pública (omite InternalOnly)
allVals, _ := svc.GetValues(ctx, "lead", "lead_1")
pubVals, _ := svc.GetPublicValues(ctx, "lead", "lead_1")

// Busca composta por valores de campos personalizados
entityIDs, _ := svc.FindEntityIDs(ctx, "lead", customfields.QueryFilter{
	Logic: customfields.LogicAnd,
	Clauses: []customfields.FilterClause{
		{FieldKey: "receita_anual_cents", Op: customfields.OpGte, Value: int64(10000000)},
	},
	Limit: 50,
})

// JSON Schema Draft 2020-12 para formulários front-end e tools de ai/agents
schema, _ := svc.ExportJSONSchema(ctx, "lead")
_, _, _, _ = err, allVals, pubVals, schema
_ = entityIDs
```

## Métodos de `Service`

- **Definições:** `CreateDefinition(ctx, input)`, `UpdateDefinition(ctx, id, input)`, `ArchiveDefinition(ctx, id)`, `GetDefinition(ctx, id)`, `ListDefinitions(ctx, filter)`.
- **Valores por Entidade:** `SetValues(ctx, entityType, entityID, values)`, `PatchValues(ctx, entityType, entityID, patch)`, `GetValues(ctx, entityType, entityID)`, `GetPublicValues(ctx, entityType, entityID)`, `DeleteByEntity(ctx, entityType, entityID)`.
- **Busca e Schema:** `FindEntityIDs(ctx, entityType, filter)`, `ExportJSONSchema(ctx, entityType)`, `ExportPublicJSONSchema(ctx, entityType)`.

## Persistência e Migrations

- `NewMemoryStore()`: store thread-safe em memória.
- `NewSQLStore(db, opts...)`: usa `?` por padrão (SQLite/MySQL/D1); adicione `WithPostgresPlaceholders()` para PostgreSQL (`$1, $2, ...`).
- `Migrations() fs.FS`: embute `0001_create_customfields_tables.sql` (`custom_field_definitions` e `custom_field_values` com `tenant_id NOT NULL`).

## Eventos (`runtime/events`)

- `customfields.definition.created`
- `customfields.definition.updated`
- `customfields.definition.archived`
- `customfields.values.updated`
- `customfields.values.deleted`

## Validação Offline

```bash
go test -race -v ./modules/customfields/...
```

## Links Diretos

- README: `modules/customfields/README.md`
- Guia completo: `docs/modules/customfields.md`
