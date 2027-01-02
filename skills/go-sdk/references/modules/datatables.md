# Referência: `modules/datatables`

Tabelas dinâmicas tipadas (`ModeStructured`) e coleções JSON livres (`ModeDocument`) multi-tenant *fail-closed* com evolução de colunas em tempo real, consultas *dot-notation*, JSON Merge Patch (RFC 7396), `UpsertRow`, agregações com `GroupBy`, CSV seguro e exportação de JSON Schema para agentes de IA sobre SQL portável.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/datatables
```

- **Pacote:** `datatables`
- **Dependências:** `core/identity`, `core/tenant`, `infra/csv`, `runtime/events`

## Quando usar e integrações

Use quando usuários finais ou agentes de IA precisarem criar, evoluir e consultar tabelas customizadas ou coleções de documentos JSON em runtime sem alterar o DDL físico do banco de dados.

- **`ModeStructured` vs `ModeDocument`**: escolha `ModeStructured` para cadastros com colunas tipadas, `Unique`, `Required`, `Options` e relações (`ColumnRelation`); escolha `ModeDocument` para payloads JSON aninhados livres com validação parcial opcional (`JSONSchema`) e `InferColumns` para sugerir promoção a schema estruturado.
- **`infra/csv`**: `ImportCSV` faz streaming com coerção automática de tipos e upsert opcional (`MatchField`); `ExportCSV` ativa `SanitizeFormulas: true` por padrão contra *CSV Formula Injection*.
- **`runtime/events`**: publica `datatables.table.*` e `datatables.row.{created,updated,deleted}` com `actor_id` extraído de `core/identity`.
- **Agentes de IA**: `ExportTableJSONSchema` devolve o schema Draft 2020-12 atualizado da tabela para *Tool Calling* e `StructuredOutput`.

## Exemplo rápido

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/datatables"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	svc := datatables.NewService(datatables.NewMemoryStore())

	tbl, err := svc.CreateTable(ctx, datatables.Table{
		Slug: "pedidos",
		Name: "Pedidos",
		Mode: datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "order_id", Name: "Pedido", Type: datatables.ColumnText, Required: true, Unique: true},
			{Key: "status", Name: "Status", Type: datatables.ColumnSelect, Options: []string{"pending", "paid"}, DefaultValue: "pending"},
			{Key: "total_cents", Name: "Total", Type: datatables.ColumnMoneyCents, Required: true},
		},
	})
	if err != nil {
		panic(err)
	}

	_, _ = svc.UpsertRow(ctx, tbl.ID, "order_id", map[string]any{
		"order_id":    "PED-001",
		"status":      "paid",
		"total_cents": int64(49900),
	})

	res, _ := svc.QueryRows(ctx, tbl.ID, datatables.Query{
		Filter: &datatables.Filter{Field: "status", Op: datatables.OpEq, Value: "paid"},
		Sort:   []datatables.SortField{{Field: "total_cents", Desc: true}},
		Limit:  20,
	})
	fmt.Println("Pedidos pagos:", res.Total)
}
```

## Principais tipos, opções e métodos

- **Modos e Dialetos:** `ModeStructured`, `ModeDocument`; `DialectGeneric`, `DialectPostgres`, `DialectSQLite`, `DialectMySQL`.
- **Tipos de Coluna (`ColumnType`):** `text`, `textarea`, `integer`, `number`, `money_cents` (`int64`), `boolean`, `date`, `datetime`, `select`, `multi_select`, `email`, `url`, `json`, `relation`.
- **Opções `Service`:** `WithEventBus(bus)`, `WithClock(fn)`, `WithDialect(dialect)`.
- **Persistência:** `Store`, `NewMemoryStore()`, `NewSQLStore(db, WithPostgresPlaceholders(), WithStoreDialect(d))`, `Migrations() fs.FS`.
- **Schema e Tabelas:** `CreateTable`, `GetTable`, `GetTableBySlug`, `ListTables`, `DeleteTable`, `AddColumn`, `UpdateColumn`, `RemoveColumn`, `ReorderColumns`, `InferColumns`.
- **CRUD e Lote:** `InsertRow`, `InsertRows`, `GetRow`, `UpdateRow`, `PatchRow` (RFC 7396), `UpsertRow(ctx, tableID, matchField, data)`, `DeleteRow`, `DeleteRows(ctx, tableID, filter)`.
- **Consultas, Agregações e IO:** `QueryRows` (`eq`, `neq`, `gt`, `gte`, `lt`, `lte`, `contains`, `starts_with`, `ends_with`, `in`, `not_in`, `is_null`, `not_null`, `Search`, `Sort`, `Limit`, `Offset`), `Aggregate` (`count`, `sum`, `avg`, `min`, `max` + `GroupBy`), `ImportCSV`, `ExportCSV`, `ExportJSON`, `ExportTableJSONSchema`.

## Eventos e Erros Sentinela

- **Eventos:** `datatables.table.created`, `datatables.table.updated`, `datatables.table.deleted`, `datatables.table.column_added`, `datatables.table.column_updated`, `datatables.table.column_removed`, `datatables.table.columns_reordered`, `datatables.row.created`, `datatables.row.updated`, `datatables.row.deleted`.
- **Erros:** `tenant.ErrMissingTenant`, `ErrNotFound`, `ErrAlreadyExists`, `ErrValidation`, `ErrUniqueViolation`, `ErrNilDB`.

## Persistência SQL e Migrations

```go
store, err := datatables.NewSQLStore(sqlDB, datatables.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := datatables.NewService(store, datatables.WithDialect(datatables.DialectPostgres))
```

Exportação para Laravel (`dt_tables`, `dt_columns`, `dt_rows`):

```bash
gosdk migrations export --modules datatables --format laravel
```

## Links diretos

- README: `modules/datatables/README.md`
- Guia completo: `docs/modules/datatables.md`
