# Módulo `modules/datatables`

O módulo `github.com/promovaweb/go-sdk/modules/datatables` fornece tabelas dinâmicas tipadas (`ModeStructured`) e coleções de documentos JSON livres (`ModeDocument`) com CRUD em tempo real, evolução de colunas sem `ALTER TABLE`, consultas com caminhos *dot-notation*, JSON Merge Patch (RFC 7396), agregações analíticas com `GroupBy`, importação/exportação CSV segura e exportação de JSON Schema para agentes de IA sobre um schema SQL fixo e portável (PostgreSQL, SQLite, MySQL/MariaDB e Cloudflare D1).

## Visão Geral e Casos de Uso

Escolha `modules/datatables` quando sua aplicação ou seus agentes precisarem de:

- **Tabelas criadas por usuários ou agentes em runtime (`ModeStructured`)**: CRMs customizáveis, catálogos operacionais, listas de tarefas estruturadas, planilhas internas e cadastros específicos por cliente sem gerar migrations DDL dinâmicas por tenant.
- **Coleções JSON flexíveis com promoção gradual de schema (`ModeDocument`)**: ingestão rápida de webhooks, memória estruturada de automações e telemetria aninhada, com `PatchRow` (RFC 7396), validação parcial via `JSONSchema` e sugestão automática de colunas via `InferColumns`.
- **Automações idempotentes e ferramentas de IA**: `UpsertRow(ctx, tableID, matchField, data)` evita duplicidades em execuções repetidas de agentes, enquanto `ExportTableJSONSchema` entrega a definição atualizada da tabela no formato JSON Schema Draft 2020-12.
- **Relatórios e intercâmbio CSV seguro**: `Aggregate` calcula `count`, `sum`, `avg`, `min` e `max` com `GroupBy` (inclusive em subcampos JSON), e `ImportCSV`/`ExportCSV` utilizam `infra/csv` com proteção nativa contra *CSV Formula Injection*.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/datatables
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/datatables`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant`, `infra/csv` e `runtime/events` (zero dependências externas e zero CGO).

## Arquitetura, Modos e Segurança

- **Multi-tenant *fail-closed***: todos os métodos de `Service` exigem um tenant válido no `context.Context` via `tenant.Require(ctx)`.
- **Precisão financeira**: o tipo `ColumnMoneyCents` armazena e valida valores monetários exclusivamente em `int64` (centavos).
- **Integridade entre tabelas dinâmicas**: colunas `ColumnRelation` validam se a tabela destino e o `Row.ID` referenciado existem dentro do mesmo tenant.
- **Portabilidade SQL + Pushdown opcional**: funciona de modo idêntico em qualquer banco SQL com `DialectGeneric`, permitindo ativar `WithDialect(DialectPostgres | DialectSQLite | DialectMySQL)` para acelerar filtros simples em SQL nativo com fallback automático para o motor Go.

## Exemplos Completos de Código

### 1. Tabela Estruturada com `UpsertRow`, Evolução de Coluna e Agregação

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/datatables"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := datatables.NewService(
		datatables.NewMemoryStore(),
		datatables.WithEventBus(bus),
	)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	tbl, err := svc.CreateTable(ctx, datatables.Table{
		Slug: "oportunidades",
		Name: "Oportunidades",
		Mode: datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "code", Name: "Código", Type: datatables.ColumnText, Required: true, Unique: true},
			{Key: "region", Name: "Região", Type: datatables.ColumnSelect, Options: []string{"SUL", "SUDESTE"}, Required: true},
			{Key: "value_cents", Name: "Valor", Type: datatables.ColumnMoneyCents, Required: true},
		},
	})
	if err != nil {
		panic(err)
	}

	_, _ = svc.UpsertRow(ctx, tbl.ID, "code", map[string]any{
		"code":        "OP-101",
		"region":      "SUDESTE",
		"value_cents": int64(250000),
	})

	// Adiciona nova coluna ao vivo preenchendo valor padrão nas linhas existentes
	_, _ = svc.AddColumn(ctx, tbl.ID, datatables.Column{
		Key:          "owner_email",
		Name:         "Responsável",
		Type:         datatables.ColumnEmail,
		DefaultValue: "comercial@acme.com.br",
	})

	agg, err := svc.Aggregate(ctx, tbl.ID, datatables.AggregateQuery{
		Op:      datatables.AggSum,
		Field:   "value_cents",
		GroupBy: []string{"region"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Total de linhas=%d Buckets=%+v\n", agg.TotalRows, agg.Buckets)
}
```

### 2. Coleção JSON (`ModeDocument`), *Dot-Notation* e JSON Merge Patch

```go
coll, _ := svc.CreateTable(ctx, datatables.Table{
	Slug: "telemetria-agentes",
	Name: "Telemetria de Agentes",
	Mode: datatables.ModeDocument,
})

row, _ := svc.InsertRow(ctx, coll.ID, map[string]any{
	"customer": map[string]any{"address": map[string]any{"city": "Curitiba"}},
	"metrics":  map[string]any{"score": 88.5, "draft": true},
})

// Atualiza score e remove a chave "draft" via RFC 7396
_, _ = svc.PatchRow(ctx, coll.ID, row.ID, map[string]any{
	"metrics": map[string]any{"score": 95.0, "draft": nil},
})

page, _ := svc.QueryRows(ctx, coll.ID, datatables.Query{
	Filter: &datatables.Filter{Field: "customer.address.city", Op: datatables.OpEq, Value: "Curitiba"},
	Sort:   []datatables.SortField{{Field: "metrics.score", Desc: true}},
	Limit:  10,
})
_ = page
```

## Persistência SQL e Migrations

```go
sqlStore, err := datatables.NewSQLStore(sqlDB, datatables.WithPostgresPlaceholders())
if err != nil {
	return err
}
svc := datatables.NewService(sqlStore, datatables.WithDialect(datatables.DialectPostgres))
```

As migrations embarcadas em `datatables.Migrations()` criam `dt_tables`, `dt_columns` e `dt_rows` com `tenant_id NOT NULL` e índices compostos. Para exportar em projetos Laravel:

```bash
gosdk migrations export --modules datatables --format laravel
```

## Referência Rápida da API

- **Modos e Dialetos:** `TableMode` (`ModeStructured`, `ModeDocument`), `Dialect` (`DialectGeneric`, `DialectPostgres`, `DialectSQLite`, `DialectMySQL`).
- **Colunas (`ColumnType`):** `text`, `textarea`, `integer`, `number`, `money_cents`, `boolean`, `date`, `datetime`, `select`, `multi_select`, `email`, `url`, `json`, `relation`.
- **Operadores (`FilterOp` e `AggregateOp`):** `eq`, `neq`, `gt`, `gte`, `lt`, `lte`, `contains`, `starts_with`, `ends_with`, `in`, `not_in`, `is_null`, `not_null`; agregações `count`, `sum`, `avg`, `min`, `max`.
- **Métodos de `Service`:** `CreateTable`, `GetTable`, `GetTableBySlug`, `ListTables`, `DeleteTable`, `AddColumn`, `UpdateColumn`, `RemoveColumn`, `ReorderColumns`, `InferColumns`, `InsertRow`, `InsertRows`, `GetRow`, `UpdateRow`, `PatchRow`, `UpsertRow`, `DeleteRow`, `DeleteRows`, `QueryRows`, `Aggregate`, `ImportCSV`, `ExportCSV`, `ExportJSON`, `ExportTableJSONSchema`.
- **Eventos (`runtime/events`):** `datatables.table.*`, `datatables.row.created`, `datatables.row.updated`, `datatables.row.deleted`.
- **Erros sentinela:** `ErrNotFound`, `ErrAlreadyExists`, `ErrValidation`, `ErrUniqueViolation`, `ErrNilDB`.

## Links Úteis

- [README do módulo](../../modules/datatables/README.md)
- [Código-fonte](../../modules/datatables/)
