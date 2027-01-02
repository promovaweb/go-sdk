# `modules/datatables`: Tabelas Dinâmicas e Coleções JSON com CRUD em Tempo Real

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/datatables.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/datatables)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O pacote `datatables` (`github.com/promovaweb/go-sdk/modules/datatables`) entrega tabelas dinâmicas tipadas (`ModeStructured`) e coleções de documentos JSON livres (`ModeDocument`) com CRUD em tempo real, evolução de schema ao vivo, consultas com *dot-notation*, JSON Merge Patch (RFC 7396), agregações analíticas com `GroupBy`, importação e exportação CSV protegida contra *Formula Injection* e geração de JSON Schema para agentes de IA sobre um schema SQL fixo e 100% portável (PostgreSQL, SQLite, MySQL/MariaDB e Cloudflare D1).

## Instalação e Dependências

Requer Go `1.27` ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/datatables
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/datatables`
- **Pacote Go:** `datatables`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk`:
  - `github.com/promovaweb/go-sdk/core/identity`
  - `github.com/promovaweb/go-sdk/core/tenant`
  - `github.com/promovaweb/go-sdk/infra/csv`
  - `github.com/promovaweb/go-sdk/runtime/events`
- **Dependências externas:** zero bibliotecas de terceiros, zero CGO e zero diretivas `replace`.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Arquitetura e Estrutura do Módulo

```text
modules/datatables/
  doc.go         -> visão geral do pacote datatables
  types.go       -> TableMode, Dialect, ColumnType, Table, Column, Row, Query, AggregateQuery e erros
  query.go       -> motor dot-notation, filtros AND/OR, RFC 7396 Merge Patch, Aggregate e InferColumns
  io.go          -> ImportCSV, ExportCSV (anti Formula Injection), ExportJSON e ExportTableJSONSchema
  store.go       -> interface Store, DialectQueryableStore e MemoryStore thread-safe
  sql_store.go   -> SQLStore sobre *sql.DB (? e $1) + pushdown SQL por dialeto com fallback em Go
  migrations.go  -> Migrations() fs.FS embarcando migrations/0001_create_datatables_tables.sql
  service.go     -> Service multi-tenant fail-closed, evolução de colunas, CRUD, Upsert e eventos
```

Todas as operações de `Service` são **multi-tenant *fail-closed*** via `tenant.Require(ctx)`: chamadas sem tenant válido no `context.Context` falham imediatamente com `tenant.ErrMissingTenant` antes de tocar no `Store`. Quando há um `identity.Actor` no contexto, `CreatedBy`, `UpdatedBy` e o metadado `actor_id` nos eventos são preenchidos automaticamente.

---

## `ModeStructured` vs `ModeDocument`

O módulo oferece dois modos complementares sobre as mesmas tabelas físicas (`dt_tables`, `dt_columns` e `dt_rows`):

| Característica | `ModeStructured` (Tabela Estruturada) | `ModeDocument` (Coleção JSON) |
| --- | --- | --- |
| **Declaração prévia de colunas** | Obrigatória (`Columns []Column`); chaves desconhecidas são rejeitadas. | Não exigida; aceita objetos e arrays JSON arbitrariamente aninhados. |
| **Tipagem e coerção** | 14 tipos (`text`, `textarea`, `integer`, `number`, `money_cents` em `int64`, `boolean`, `date`, `datetime`, `select`, `multi_select`, `email`, `url`, `json`, `relation`). | Validação opcional via `JSONSchema` (`type`, `required`, `properties`, `enum`, `minimum`, `maximum`, `minLength`, `maxLength`, `additionalProperties`). |
| **Restrições por campo** | `Required`, `Unique`, `Options`, `DefaultValue` e integridade referencial em `RelationTableID`. | `JSONSchema` parcial ou estrito + `PatchRow` via JSON Merge Patch (RFC 7396). |
| **Evolução de schema** | `AddColumn` (com backfill automático de `DefaultValue`), `UpdateColumn`, `RemoveColumn` e `ReorderColumns`. | `InferColumns(ctx, tableID)` analisa os documentos existentes e sugere colunas estruturadas prontas para promoção. |
| **Consultas e Agregações** | Filtros compostos `AND`/`OR`, busca textual, ordenação multi-campo e `Aggregate` + `GroupBy`. | Mesmo motor completo, incluindo caminhos aninhados *dot-notation* (`customer.address.city`, `metrics.score`). |
| **JSON Schema para Agentes** | `ExportTableJSONSchema` gera Draft 2020-12 fiel às colunas, opções (`enum`) e campos obrigatórios. | `ExportTableJSONSchema` exporta o `JSONSchema` configurado ou infere propriedades automaticamente a partir dos documentos. |

### Tipos de Coluna Suportados (`ColumnType`)

- `text` e `textarea`: textos curtos ou multilinhas.
- `integer`: inteiros de 64 bits (`int64`).
- `number`: ponto flutuante (`float64`).
- `money_cents`: valores monetários exatos em centavos (`int64`), evitando erros de arredondamento IEEE-754.
- `boolean`: `true` ou `false` (aceita coerção segura em importações CSV como `"true"`, `"1"`, `"sim"`).
- `date`: data normalizada no formato ISO `YYYY-MM-DD`.
- `datetime`: data e hora UTC normalizadas em `RFC3339`.
- `select`: opção única validada contra `Column.Options`.
- `multi_select`: lista de opções (`[]string`) sem duplicatas validada contra `Column.Options`.
- `email`: endereço de e-mail validado via `net/mail` e normalizado em minúsculas.
- `url`: URL absoluta `http` ou `https` validada via `net/url`.
- `json`: objeto, array ou valor JSON arbitrário dentro de uma tabela estruturada.
- `relation`: referência ao `Row.ID` de outra tabela dinâmica do mesmo tenant (`Column.RelationTableID`).

---

## Exemplos Reais de Uso em Go

### 1. Modo Estruturado: Criação, Validação, Evolução de Colunas, Upsert e CSV

```go
package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/datatables"
)

func main() {
	svc := datatables.NewService(datatables.NewMemoryStore())

	ctx := tenant.MustWithTenant(context.Background(), "promovaweb")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:   "agt_comercial",
		Type: identity.TypeAgent,
	})

	leads, err := svc.CreateTable(ctx, datatables.Table{
		Slug:        "leads-qualificados",
		Name:        "Leads Qualificados",
		Description: "Base dinâmica operada pelo agente comercial",
		Mode:        datatables.ModeStructured,
		Columns: []datatables.Column{
			{Key: "email", Name: "E-mail", Type: datatables.ColumnEmail, Required: true, Unique: true},
			{Key: "company", Name: "Empresa", Type: datatables.ColumnText, Required: true},
			{Key: "mrr_cents", Name: "MRR (centavos)", Type: datatables.ColumnMoneyCents, DefaultValue: int64(0)},
			{Key: "stage", Name: "Etapa", Type: datatables.ColumnSelect, Options: []string{"novo", "qualificado", "fechado"}, DefaultValue: "novo"},
		},
	})
	if err != nil {
		panic(err)
	}

	// UpsertRow por campo único: insere se não existir, atualiza via Merge Patch se já existir
	up, err := svc.UpsertRow(ctx, leads.ID, "email", map[string]any{
		"email":     "contato@cliente.com.br",
		"company":   "Cliente S.A.",
		"mrr_cents": int64(149900),
		"stage":     "qualificado",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Linha %s (criada=%v)\n", up.Row.ID, up.Created)

	// Evolução de schema em tempo real com backfill automático nas linhas existentes
	leads, err = svc.AddColumn(ctx, leads.ID, datatables.Column{
		Key:          "channel",
		Name:         "Canal de Origem",
		Type:         datatables.ColumnSelect,
		Options:      []string{"whatsapp", "organico", "indicacao"},
		Required:     true,
		DefaultValue: "whatsapp",
	})
	if err != nil {
		panic(err)
	}

	// Importação CSV em streaming com upsert por e-mail
	csvPayload := "email;company;mrr_cents;stage;channel\n" +
		"contato@cliente.com.br;Cliente S.A.;199900;fechado;whatsapp\n" +
		"novo@empresa.io;Empresa IO;89900;novo;organico\n"

	imp, err := svc.ImportCSV(ctx, leads.ID, strings.NewReader(csvPayload), datatables.CSVImportOptions{
		MatchField: "email",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("CSV importado: criados=%d atualizados=%d\n", imp.Created, imp.Updated)

	// Exportação CSV com sanitização anti Formula Injection ativada por padrão
	var out bytes.Buffer
	if err := svc.ExportCSV(ctx, leads.ID, &out, datatables.Query{}); err != nil {
		panic(err)
	}
	fmt.Println(out.String())
}
```

### 2. Modo Documento: JSON Aninhado, *Dot-Notation*, JSON Merge Patch e `InferColumns`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/datatables"
)

func operarColecaoJSON() {
	svc := datatables.NewService(datatables.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	sessions, err := svc.CreateTable(ctx, datatables.Table{
		Slug: "agent-runs",
		Name: "Execuções de Agentes",
		Mode: datatables.ModeDocument,
	})
	if err != nil {
		panic(err)
	}

	doc, err := svc.InsertRow(ctx, sessions.ID, map[string]any{
		"agent_name": "assistente-suporte",
		"customer": map[string]any{
			"name": "Mariana Alves",
			"address": map[string]any{
				"city":  "São Paulo",
				"state": "SP",
			},
		},
		"metrics": map[string]any{
			"score":      94.5,
			"temp_debug": "remover-depois",
		},
	})
	if err != nil {
		panic(err)
	}

	// PatchRow segue RFC 7396 (JSON Merge Patch): atualiza subcampos e remove chaves com nil
	_, err = svc.PatchRow(ctx, sessions.ID, doc.ID, map[string]any{
		"metrics": map[string]any{
			"score":      97.0,
			"temp_debug": nil, // chave removida
		},
	})
	if err != nil {
		panic(err)
	}

	// Consulta usando caminhos dot-notation aninhados
	res, err := svc.QueryRows(ctx, sessions.ID, datatables.Query{
		Filters: []datatables.Filter{
			{Field: "customer.address.city", Op: datatables.OpEq, Value: "São Paulo"},
			{Field: "metrics.score", Op: datatables.OpGte, Value: 90},
		},
		Sort:  []datatables.SortField{{Field: "metrics.score", Desc: true}},
		Limit: 20,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Total encontrado:", res.Total)

	// Sugere colunas estruturadas a partir dos documentos acumulados
	suggestedCols, _ := svc.InferColumns(ctx, sessions.ID)
	for _, col := range suggestedCols {
		fmt.Printf("Coluna sugerida: %s (%s, required=%v)\n", col.Key, col.Type, col.Required)
	}
}
```

### 3. Agregações com `GroupBy`, Exportação de JSON Schema para Agentes e Eventos em Tempo Real

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/datatables"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func relatorioEIntegracaoComAgente() {
	bus := events.NewBus()
	defer bus.Close()

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	sub, _ := bus.Subscribe(ctx, "datatables.row.*")
	defer sub.Close()

	svc := datatables.NewService(
		datatables.NewMemoryStore(),
		datatables.WithEventBus(bus),
	)

	tbl, _ := svc.CreateTable(ctx, datatables.Table{
		Slug: "assinaturas",
		Name: "Assinaturas",
		Mode: datatables.ModeDocument,
	})

	_, _ = svc.InsertRows(ctx, tbl.ID, []map[string]any{
		{"plan": map[string]any{"tier": "pro"}, "amount_cents": int64(29900)},
		{"plan": map[string]any{"tier": "pro"}, "amount_cents": int64(29900)},
		{"plan": map[string]any{"tier": "enterprise"}, "amount_cents": int64(149900)},
	})

	// Agregação multi-métrica agrupada por caminho JSON aninhado (plan.tier)
	agg, err := svc.Aggregate(ctx, tbl.ID, datatables.AggregateQuery{
		GroupBy: []string{"plan.tier"},
		Metrics: []datatables.AggregateMetric{
			{Alias: "assinantes", Op: datatables.AggCount},
			{Alias: "receita_cents", Op: datatables.AggSum, Field: "amount_cents"},
			{Alias: "ticket_medio", Op: datatables.AggAvg, Field: "amount_cents"},
		},
	})
	if err != nil {
		panic(err)
	}
	for _, b := range agg.Buckets {
		fmt.Printf("Plano %v -> %+v\n", b.Group["plan.tier"], b.Values)
	}

	// Gera JSON Schema Draft 2020-12 pronto para Tool Calling / StructuredOutput de LLMs
	schema, _ := svc.ExportTableJSONSchema(ctx, tbl.ID)
	rawSchema, _ := json.MarshalIndent(schema, "", "  ")
	fmt.Println(string(rawSchema))
}
```

---

## Motor de Query, Operadores e Eventos

### Operadores de Filtro (`FilterOp`)

| Operador | Descrição |
| --- | --- |
| `eq` / `neq` | Igualdade ou diferença (com coerção numérica e booleana segura). |
| `gt` / `gte` / `lt` / `lte` | Comparação ordenada para números (`int64`, `float64`), datas ISO/RFC3339 e textos. |
| `contains` | Substring case-insensitive em textos ou pertinência de item em slices (`multi_select` / arrays JSON). |
| `starts_with` / `ends_with` | Prefixo ou sufixo textual case-insensitive. |
| `in` / `not_in` | Pertinência em conjunto de valores (`[]string`, `[]int`, `[]int64`, `[]float64`, `[]any`). |
| `is_null` / `not_null` | Verifica ausência/valor nulo ou presença de valor não nulo no caminho *dot-notation*. |

### Tópicos Publicados em `runtime/events`

- `datatables.table.created`, `datatables.table.updated`, `datatables.table.deleted`
- `datatables.table.column_added`, `datatables.table.column_updated`, `datatables.table.column_removed`, `datatables.table.columns_reordered`
- `datatables.row.created`, `datatables.row.updated`, `datatables.row.deleted`

---

## Persistência Multi-Banco (`SQLStore`), Dialetos e Migrations SQL

A função `datatables.Migrations() fs.FS` expõe `0001_create_datatables_tables.sql` via `//go:embed`, compatível com `infra/db.Migrator` e com exportação pelo CLI `gosdk`:

```bash
gosdk migrations export --modules datatables --format laravel
```

### Tabelas Físicas do Schema Portável

- `dt_tables`: definição das tabelas e coleções (`id`, `tenant_id NOT NULL`, `slug`, `name`, `description`, `mode`, `json_schema_json`, `created_by`, `created_at`, `updated_at`), com chave primária `(tenant_id, id)` e unicidade `(tenant_id, slug)`.
- `dt_columns`: colunas estruturadas (`id`, `tenant_id NOT NULL`, `table_id`, `col_key`, `name`, `description`, `col_type`, `required`, `is_unique`, `options_json`, `default_value_json`, `relation_table_id`, `position`, `created_at`, `updated_at`), com unicidade `(tenant_id, table_id, col_key)` e índice `(tenant_id, table_id, position)`.
- `dt_rows`: registros JSON (`id`, `tenant_id NOT NULL`, `table_id`, `data_json`, `created_by`, `updated_by`, `created_at`, `updated_at`), com índices compostos `(tenant_id, table_id, created_at)` e `(tenant_id, table_id, updated_at)`.

### Configuração por Banco e Pushdown Opcional (`WithDialect`)

Por padrão (`DialectGeneric`), o módulo executa SQL universal compatível com qualquer banco relacional e processa filtros JSON em Go. Ao configurar `WithDialect`, o `SQLStore` gera expressões SQL nativas parametrizadas (`json_extract` no SQLite/D1, `jsonb #>>` no PostgreSQL, `JSON_UNQUOTE(JSON_EXTRACT(...))` no MySQL/MariaDB) para filtros simples, mantendo fallback automático e transparente para o motor Go:

```go
// PostgreSQL ($1, $2... + pushdown jsonb):
pgStore, err := datatables.NewSQLStore(sqlDB, datatables.WithPostgresPlaceholders())
svcPG := datatables.NewService(pgStore, datatables.WithDialect(datatables.DialectPostgres))

// SQLite ou Cloudflare D1 (? + pushdown json_extract):
sqliteStore, err := datatables.NewSQLStore(sqlDB)
svcSQLite := datatables.NewService(sqliteStore, datatables.WithDialect(datatables.DialectSQLite))

// MySQL ou MariaDB (? + pushdown JSON_EXTRACT):
mysqlStore, err := datatables.NewSQLStore(sqlDB)
svcMySQL := datatables.NewService(mysqlStore, datatables.WithDialect(datatables.DialectMySQL))
```

---

## Erros Sentinela

| Erro | Quando ocorre |
| --- | --- |
| `tenant.ErrMissingTenant` | Contexto sem tenant válido (*fail-closed*). |
| `ErrNotFound` | Tabela, coluna ou linha inexistente no tenant atual. |
| `ErrAlreadyExists` | Slug de tabela ou chave de coluna duplicada no mesmo escopo. |
| `ErrValidation` | Tipo inválido, opção fora de `Options`, campo obrigatório ausente, `JSONSchema` violado ou filtro malformado. |
| `ErrUniqueViolation` | Valor duplicado em coluna marcada com `Unique: true`. |
| `ErrNilDB` | `NewSQLStore` chamado com `*sql.DB` nulo. |

---

## Testes Offline

A suíte de testes é 100% offline (zero rede externa e zero CGO) e validada com detector de corrida (`-race`):

```bash
cd modules/datatables && go vet ./... && go test -race -v ./...
```

Os testes cobrem isolamento multi-tenant *fail-closed*, todos os 14 tipos de `ModeStructured`, unicidade, evolução ao vivo de colunas (`AddColumn`, `UpdateColumn`, `RemoveColumn`, `ReorderColumns`), `ModeDocument` com JSON aninhado, *dot-notation*, JSON Merge Patch (RFC 7396), `InferColumns`, `UpsertRow`, `Aggregate` + `GroupBy`, importação/exportação CSV anti *Formula Injection*, `ExportTableJSONSchema`, eventos em `runtime/events`, `Migrations() fs.FS`, `SQLStore` (`?` e `$1`), dialetos SQL com fallback e segurança concorrente sob `-race`.

---

## Licença

Distribuído sob a licença [MIT](../../LICENSE).
