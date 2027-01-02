# Módulo `modules/customfields`

O módulo `github.com/promovaweb/go-sdk/modules/customfields` (pacote `customfields`) fornece campos personalizados polimórficos, tipados e multi-tenant *fail-closed* para qualquer entidade do domínio (`lead`, `contact`, `user`, `deal`, `ticket`, `event`, `webinar`, `company`, etc.), com validação estrita, unicidade por campo, projeção pública vs interna, busca composta (`AND`/`OR`), exportação de JSON Schema Draft 2020-12 e persistência SQL sem CGO.

## Visão Geral e Casos de Uso

Use `modules/customfields` quando seu produto precisar permitir que cada tenant personalize entidades sem migrações manuais de banco:

- **CRM, Atendimento e Webinars**: adicione campos específicos da operação do cliente (CNPJ, MRR em centavos, segmento, canal de aquisição, data de renovação ou vínculo com outra entidade via `relation`).
- **Portais Públicos e Formulários Dinâmicos**: oculte campos sensíveis de back-office com `InternalOnly: true` usando `GetPublicValues` e gere o contrato Draft 2020-12 para o front-end com `ExportJSONSchema` ou `ExportPublicJSONSchema`.
- **Tools de Agentes de IA (`ai/agents`)**: injete o esquema retornado por `ExportJSONSchema(ctx, entityType)` diretamente na definição de parâmetros de ferramentas para extração estruturada validada.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/customfields
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/customfields`
- **Go:** `1.27+`
- **Dependências diretas:**
  - `github.com/promovaweb/go-sdk/core/identity v0.40.0`
  - `github.com/promovaweb/go-sdk/core/tenant v0.40.0`
  - `github.com/promovaweb/go-sdk/runtime/events v0.40.0`

## Tipos de Campo (`FieldType`) e Regras (`ValidationRules`)

Os 15 tipos suportados são:

- Texto e formatação: `text`, `textarea`, `email`, `url`, `phone`
- Numéricos e monetários: `integer` (`int64`), `number` (`float64`), `money_cents` (`int64` em centavos)
- Lógicos e temporais: `boolean`, `date` (`YYYY-MM-DD`), `datetime` (`RFC3339`)
- Seleção, JSON e relacionamento: `select`, `multi_select` (`[]string`), `json`, `relation`

Cada `FieldDefinition` suporta `Group` (aba/seção), `Position`, `DefaultValue`, `Searchable`, `ReadOnly`, `InternalOnly`, `Active`, `ArchivedAt` e `ValidationRules` (`Required`, `Unique`, `Min`, `Max`, `MinLen`, `MaxLen`, `Regex`, `Options []SelectOption`, `RelationEntityType`).

## Configuração e Exemplos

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

	_, err := svc.CreateDefinition(ctx, customfields.CreateDefinitionInput{
		EntityType: "deal",
		Key:        "ticket_medio_cents",
		Label:      "Ticket Médio (centavos)",
		Group:      "financeiro",
		Position:   1,
		Type:       customfields.FieldTypeMoneyCents,
		Validation: customfields.ValidationRules{Required: true},
	})
	if err != nil {
		panic(err)
	}

	_, err = svc.CreateDefinition(ctx, customfields.CreateDefinitionInput{
		EntityType:   "deal",
		Key:          "nota_risco_interna",
		Label:        "Nota Interna",
		Position:     2,
		Type:         customfields.FieldTypeText,
		InternalOnly: true,
	})
	if err != nil {
		panic(err)
	}

	_, err = svc.SetValues(ctx, "deal", "deal_42", map[string]any{
		"ticket_medio_cents": int64(199000),
		"nota_risco_interna": "Aprovar com diretoria",
	})
	if err != nil {
		panic(err)
	}

	pub, _ := svc.GetPublicValues(ctx, "deal", "deal_42")
	fmt.Println("Campos públicos:", pub) // nota_risco_interna é omitida

	ids, _ := svc.FindEntityIDs(ctx, "deal", customfields.QueryFilter{
		Logic: customfields.LogicAnd,
		Clauses: []customfields.FilterClause{
			{FieldKey: "ticket_medio_cents", Op: customfields.OpGte, Value: int64(100000)},
		},
	})
	fmt.Println("IDs filtrados:", ids)
}
```

## Busca Composta (`FindEntityIDs`) e JSON Schema

- **`FindEntityIDs(ctx, entityType, QueryFilter)`**: combina cláusulas com `LogicAnd` (`AND`, padrão) ou `LogicOr` (`OR`) usando `OpEq`, `OpNeq`, `OpGt`, `OpGte`, `OpLt`, `OpLte`, `OpContains`, `OpIn`, `OpIsNull` e `OpNotNull`, ordenando deterministicamente por `entity_id` com `Limit` e `Offset`.
- **`ExportJSONSchema(ctx, entityType)`**: retorna um `map[string]any` no padrão `https://json-schema.org/draft/2020-12/schema` contendo `properties`, `required`, `enum`, `x-options`, `x-group`, `x-position`, `x-field-type` e restrições de validação.

## Persistência SQL e Migrations Embutidas

```go
// SQLite / MySQL / Cloudflare D1 (placeholders "?")
sqliteStore, err := customfields.NewSQLStore(sqlDB)

// PostgreSQL (placeholders "$1, $2, ...")
pgStore, err := customfields.NewSQLStore(sqlDB, customfields.WithPostgresPlaceholders())
```

`customfields.Migrations()` expõe `0001_create_customfields_tables.sql` via `embed.FS`, criando `custom_field_definitions` e `custom_field_values` com `tenant_id NOT NULL`, restrição `UNIQUE (tenant_id, entity_type, field_key)` e índices compostos por tipo projetado (`value_text`, `value_number`, `value_int`).

## Eventos e Erros Sentinela

- **Eventos (`runtime/events`):** `customfields.definition.created`, `customfields.definition.updated`, `customfields.definition.archived`, `customfields.values.updated`, `customfields.values.deleted`.
- **Erros sentinela:** `ErrNotFound`, `ErrAlreadyExists`, `ErrValidation`, `ErrUniqueViolation`, `ErrReadOnly`, `ErrNilDB` e `tenant.ErrMissingTenant`.

## Testes Offline

```bash
go test -race -v ./modules/customfields/...
```

## Referências

- [README do módulo](../../modules/customfields/README.md)
- [Core Tenant](../core/tenant.md)
- [Core Identity](../core/identity.md)
- [Runtime Events](../runtime/events.md)
