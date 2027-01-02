# `modules/customfields`: Campos Personalizados Polimórficos Tipados e Multi-Tenant em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/customfields.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/customfields)

O pacote `customfields` (`github.com/promovaweb/go-sdk/modules/customfields`) permite anexar campos personalizados tipados, validados e pesquisáveis a **qualquer entidade do sistema** (`lead`, `contact`, `user`, `deal`, `ticket`, `event`, `webinar`, `company`, etc.), construído sobre `core/tenant` (isolamento *fail-closed*), `core/identity` (auditoria de ator) e `runtime/events` (eventos de ciclo de vida).

---

## Visão Geral

Sistemas SaaS B2B frequentemente exigem que cada cliente estenda o modelo de dados sem alterar o banco de dados principal. O `modules/customfields` resolve esse problema com:

- **15 tipos de dados nativos (`FieldType`)**: `text`, `textarea`, `integer`, `number`, `money_cents` (`int64` estrito em centavos), `boolean`, `date`, `datetime`, `select`, `multi_select`, `email`, `url`, `phone`, `json` e `relation`.
- **Regras declarativas de validação (`ValidationRules`)**: obrigatoriedade (`Required`), unicidade por tenant e entidade (`Unique`), limites numéricos (`Min`, `Max`), comprimento (`MinLen`, `MaxLen`), expressão regular (`Regex`), opções enumeradas (`Options []SelectOption`), entidade alvo (`RelationEntityType`), imutabilidade (`ReadOnly`) e visibilidade restrita (`InternalOnly`).
- **Projeção pública vs interna**: `GetValues` entrega todos os campos ativos para back-office e automações internas, enquanto `GetPublicValues` omite automaticamente campos marcados como `InternalOnly`.
- **Busca composta (`FindEntityIDs`)**: filtra registros combinando cláusulas `AND`/`OR` com operadores `eq`, `neq`, `gt`, `gte`, `lt`, `lte`, `contains`, `in`, `is_null` e `not_null`, com `Limit` e `Offset`.
- **Exportação JSON Schema Draft 2020-12 (`ExportJSONSchema`)**: gera esquemas prontos para renderização/validação de formulários dinâmicos no front-end e para `tools` estruturadas de `ai/agents`.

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/customfields
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/customfields`
- **Pacote Go:** `customfields`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas biblioteca padrão + `core/identity`, `core/tenant` e `runtime/events` (`v0.40.0`). Zero dependências externas e zero CGO.

---

## Tipos Suportados e Validações

| `FieldType` | Tipo Canônico em Go | Validações Aplicadas |
| --- | --- | --- |
| `text` | `string` | `Required`, `Unique`, `MinLen`, `MaxLen`, `Regex` |
| `textarea` | `string` | `Required`, `Unique`, `MinLen`, `MaxLen`, `Regex` |
| `integer` | `int64` | Inteiro exato (rejeita decimais), `Min`, `Max`, `Unique` |
| `number` | `float64` | Número finito (rejeita `NaN`/`Inf`), `Min`, `Max`, `Unique` |
| `money_cents` | `int64` | Valor monetário exato em centavos (`int64`), `Min`, `Max`, `Unique` |
| `boolean` | `bool` | Booleano estrito (`true`/`false`) |
| `date` | `string` | Formato ISO `YYYY-MM-DD` validado no calendário |
| `datetime` | `string` | Formato `RFC3339` / `RFC3339Nano` (aceita `string` ou `time.Time`) |
| `select` | `string` | Valor presente em `Validation.Options` |
| `multi_select` | `[]string` | Todos os itens em `Validation.Options`, deduplicados, `MinLen`/`MaxLen` |
| `email` | `string` | Endereço de e-mail RFC 5322 com domínio válido |
| `url` | `string` | URL absoluta com esquema `http` ou `https` e host válido |
| `phone` | `string` | Telefone internacional/nacional (`+55 11 99999-8888`, etc.) |
| `json` | `any` | Objeto, array ou primitivo JSON válido |
| `relation` | `string` | ID não vazio referenciando `Validation.RelationEntityType` |

---

## Isolamento Multi-Tenant *Fail-Closed* e Eventos

Todas as chamadas públicas do `Service` invocam `tenant.Require(ctx)` antes de tocar na camada de persistência. Se o `context.Context` não contiver um tenant válido, a operação falha imediatamente com `tenant.ErrMissingTenant`.

Quando inicializado com `WithEventBus(bus)`, o serviço publica eventos em `runtime/events` enriquecidos com `actor_id` extraído de `core/identity` quando disponível:

- `customfields.definition.created` (`EventDefinitionCreated`)
- `customfields.definition.updated` (`EventDefinitionUpdated`)
- `customfields.definition.archived` (`EventDefinitionArchived`)
- `customfields.values.updated` (`EventValuesUpdated`)
- `customfields.values.deleted` (`EventValuesDeleted`)

---

## Exemplos de Uso

### 1. Definições Tipadas, Validação Estrita, Unicidade e `GetPublicValues`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/customfields"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := customfields.NewService(
		customfields.NewMemoryStore(),
		customfields.WithEventBus(bus),
	)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	minZero := 0.0
	_, err := svc.CreateDefinition(ctx, customfields.CreateDefinitionInput{
		EntityType: "lead",
		Key:        "cnpj",
		Label:      "CNPJ",
		Group:      "dados_fiscais",
		Position:   1,
		Type:       customfields.FieldTypeText,
		Validation: customfields.ValidationRules{
			Required: true,
			Unique:   true,
			Regex:    `^[0-9]{14}$`,
		},
	})
	if err != nil {
		panic(err)
	}

	_, err = svc.CreateDefinition(ctx, customfields.CreateDefinitionInput{
		EntityType:   "lead",
		Key:          "margem_estimada_cents",
		Label:        "Margem Interna (centavos)",
		Group:        "comercial_interno",
		Position:     2,
		Type:         customfields.FieldTypeMoneyCents,
		InternalOnly: true,
		Validation:   customfields.ValidationRules{Min: &minZero},
	})
	if err != nil {
		panic(err)
	}

	_, err = svc.SetValues(ctx, "lead", "lead_101", map[string]any{
		"cnpj":                  "12345678000199",
		"margem_estimada_cents": int64(350000), // R$ 3.500,00
	})
	if err != nil {
		panic(err)
	}

	// Visão interna completa (inclui InternalOnly)
	interno, _ := svc.GetValues(ctx, "lead", "lead_101")
	fmt.Println("Interno:", interno)

	// Visão pública/portal do cliente (omite InternalOnly automaticamente)
	publico, _ := svc.GetPublicValues(ctx, "lead", "lead_101")
	fmt.Println("Público:", publico)
}
```

### 2. Filtro e Busca Composta de Entidades (`FindEntityIDs`)

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/customfields"
)

func main() {
	svc := customfields.NewService(customfields.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.CreateDefinition(ctx, customfields.CreateDefinitionInput{
		EntityType: "deal",
		Key:        "plano",
		Label:      "Plano",
		Type:       customfields.FieldTypeSelect,
		Validation: customfields.ValidationRules{
			Options: []customfields.SelectOption{
				{Value: "pro", Label: "Pro"},
				{Value: "enterprise", Label: "Enterprise"},
			},
		},
	})
	_, _ = svc.CreateDefinition(ctx, customfields.CreateDefinitionInput{
		EntityType: "deal",
		Key:        "mrr_cents",
		Label:      "MRR (centavos)",
		Type:       customfields.FieldTypeMoneyCents,
	})

	_, _ = svc.SetValues(ctx, "deal", "deal_a", map[string]any{"plano": "pro", "mrr_cents": int64(49900)})
	_, _ = svc.SetValues(ctx, "deal", "deal_b", map[string]any{"plano": "enterprise", "mrr_cents": int64(299000)})

	ids, err := svc.FindEntityIDs(ctx, "deal", customfields.QueryFilter{
		Logic: customfields.LogicAnd,
		Clauses: []customfields.FilterClause{
			{FieldKey: "plano", Op: customfields.OpIn, Value: []string{"enterprise"}},
			{FieldKey: "mrr_cents", Op: customfields.OpGte, Value: int64(100000)},
		},
		Limit:  20,
		Offset: 0,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("Negócios encontrados:", ids) // [deal_b]
}
```

### 3. Exportação de JSON Schema Draft 2020-12 para Front-end e `ai/agents`

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/customfields"
)

func main() {
	svc := customfields.NewService(customfields.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_, _ = svc.CreateDefinition(ctx, customfields.CreateDefinitionInput{
		EntityType:  "ticket",
		Key:         "severidade",
		Label:       "Severidade",
		Description: "Impacto operacional reportado",
		Group:       "triagem",
		Position:    1,
		Type:        customfields.FieldTypeSelect,
		Validation: customfields.ValidationRules{
			Required: true,
			Options: []customfields.SelectOption{
				{Value: "p1", Label: "Crítico", Color: "#DC2626"},
				{Value: "p2", Label: "Alto", Color: "#F59E0B"},
			},
		},
	})

	schema, err := svc.ExportJSONSchema(ctx, "ticket")
	if err != nil {
		panic(err)
	}

	raw, _ := json.MarshalIndent(schema, "", "  ")
	fmt.Println(string(raw))
}
```

---

## Persistência Multi-Banco e Migrations SQL

O pacote inclui duas implementações de `Store` prontas para uso:

- `NewMemoryStore()`: implementação em memória protegida por `sync.RWMutex`, ideal para testes unitários e ambientes efêmeros.
- `NewSQLStore(db *sql.DB, opts ...SQLStoreOption)`: persistência SQL pura sobre `database/sql` sem CGO. Por padrão utiliza placeholders `?` (compatível com SQLite, MySQL e Cloudflare D1); passe `WithPostgresPlaceholders()` para reescrever automaticamente as queries para `$1, $2, ...` no PostgreSQL.
- `Migrations() fs.FS`: sistema de arquivos embarcado via `//go:embed migrations/*.sql` contendo `0001_create_customfields_tables.sql` com `tenant_id NOT NULL` e índices compostos para busca por texto, número e inteiros (`money_cents`).

Tabelas criadas pela migration:

- `custom_field_definitions`: definições de campos com `UNIQUE (tenant_id, entity_type, field_key)` e índice `(tenant_id, entity_type, active, position ASC, field_key ASC)`.
- `custom_field_values`: valores polimórficos com chave primária `(tenant_id, entity_type, entity_id, field_key)` e colunas projetadas (`value_text`, `value_number`, `value_int`, `value_bool`, `value_json`) indexadas por `tenant_id`.

Exemplo de inicialização com PostgreSQL:

```go
ddl, err := fs.ReadFile(customfields.Migrations(), "0001_create_customfields_tables.sql")
if err != nil {
	return err
}
if _, err := sqlDB.ExecContext(ctx, string(ddl)); err != nil {
	return err
}

store, err := customfields.NewSQLStore(sqlDB, customfields.WithPostgresPlaceholders())
if err != nil {
	return err
}
svc := customfields.NewService(store)
```

---

## Referência Rápida da API

| Símbolo | Descrição |
| --- | --- |
| `NewService(store, opts...)` | Inicializa o serviço com `WithEventBus` e `WithClock`. |
| `CreateDefinition` / `UpdateDefinition` | Cria e altera definições tipadas de campos por `EntityType`. |
| `ArchiveDefinition` / `ListDefinitions` | Arquiva definições antigas e lista definições ativas/filtradas. |
| `SetValues` / `PatchValues` | Grava ou atualiza parcialmente valores validando regras, `Unique` e `ReadOnly`. |
| `GetValues` / `GetPublicValues` | Lê todos os valores ativos ou omite campos `InternalOnly`. |
| `DeleteByEntity` | Remove todos os valores de uma instância `(entityType, entityID)`. |
| `FindEntityIDs` | Busca `EntityID`s combinando cláusulas `AND`/`OR` e paginação. |
| `ExportJSONSchema` / `ExportPublicJSONSchema` | Exporta JSON Schema Draft 2020-12 completo ou público. |
| `Migrations()` | Retorna `fs.FS` com `0001_create_customfields_tables.sql`. |
| `ErrNotFound`, `ErrAlreadyExists`, `ErrValidation`, `ErrUniqueViolation`, `ErrReadOnly`, `ErrNilDB` | Erros sentinela do módulo. |

---

## Testes Offline

A suíte de testes é 100% offline, determinística e livre de rede ou CGO:

```bash
go test -race -v ./modules/customfields/...
```

Cobertura verificada:

- Todos os 15 `FieldType`, incluindo precisão `int64` em `money_cents` e rejeição de floats fracionários.
- Regras `Required`, `Unique`, `ReadOnly`, `Min`/`Max`, `MinLen`/`MaxLen`, `Regex` e `Options`.
- Separação entre `GetValues` e `GetPublicValues` (`InternalOnly`).
- Consultas compostas `AND`/`OR` com todos os `FilterOp` e paginação em `FindEntityIDs`.
- Geração de JSON Schema Draft 2020-12 (`ExportJSONSchema` e `ExportPublicJSONSchema`).
- Publicação de eventos em `runtime/events`, `Migrations() fs.FS` e `SQLStore` (`?` e `$1`).
- Isolamento multi-tenant *fail-closed* e escrita concorrente sob `-race`.

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.
