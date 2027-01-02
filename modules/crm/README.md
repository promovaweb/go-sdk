# `modules/crm`: Suíte Comercial Headless Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/crm.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/crm)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O módulo `modules/crm` fornece uma suíte completa de CRM comercial headless
multi-tenant fail-closed, escrita apenas com a biblioteca padrão do Go. Reúne
empresas e contatos, pipelines e estágios (com `RottenDays`), negócios (`Deal`)
com vínculo a conversas de chat (`ConversationIDs`) e movimentação/clonagem
entre funis, propostas comerciais com numeração sequencial (`PROP-AAAA-00001`)
e renderização HTML pronta para PDF (`infra/pdf`), atividades comerciais,
timeline 360 e forecast/analytics comercial.

Todos os valores monetários são representados exclusivamente em `int64`
centavos.

Use este módulo quando sua aplicação precisar de:

- Gestão comercial B2B completa (empresas, contatos, funis e negócios).
- Controle de negócios parados com base em `RottenDays`.
- Geração de propostas comerciais numeradas e renderizáveis em HTML/PDF.
- Forecast ponderado por probabilidade do estágio e analytics por período.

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Instalação e Dependências

Requer Go 1.27 ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/crm
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/crm`
- **Dependências internas:** `core/identity`, `core/tenant`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Toda operação de `Service` exige um tenant válido em `context.Context` via
`tenant.Require(ctx)`. Sem tenant, as chamadas falham com
`tenant.ErrMissingTenant`. Numeração de propostas (`PROP-AAAA-00001`), funis,
empresas e negócios ficam estritamente isolados por `tenantID`.

### Precisão Monetária (`int64` centavos)

Campos como `ValueCents`, `UnitPriceCents` e `WeightedCents` utilizam `int64`
em centavos. Use `crm.FormatCents(cents, currency)` para formatação segura de
exibição.

### Arquitetura do Pacote

```text
modules/crm/
  types.go          -> Company, Contact, Pipeline, Stage, Deal, Proposal, erros
  service.go        -> Service, opções With*, regras de funil e forecast
  proposal_html.go  -> RenderProposalHTML e FormatCents
  store.go          -> interface Store e MemoryStore thread-safe
  sql_store.go      -> SQLStore sobre *sql.DB (PostgreSQL e SQLite)
  migrations.go     -> Migrations() fs.FS embutido via //go:embed
```

---

## Exemplos de Uso

### 1. Criar Empresa, Pipeline, Estágio e Negócio

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/crm"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := crm.NewService(crm.NewMemoryStore(), crm.WithEventBus(bus))
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{ID: "rep_1", Type: identity.TypeUser})

	comp, _ := svc.CreateCompany(ctx, crm.Company{
		Name:     "Cliente Exemplo",
		Domain:   "exemplo.com.br",
		Industry: "SaaS",
	})
	pip, _ := svc.CreatePipeline(ctx, crm.Pipeline{
		Name:      "Vendas",
		Currency:  "BRL",
		IsDefault: true,
	})
	stProp, _ := svc.AddStage(ctx, crm.Stage{
		PipelineID:  pip.ID,
		Name:        "Proposta",
		Probability: 60,
		Kind:        crm.StageOpen,
		RottenDays:  7,
		Position:    1,
	})

	deal, _ := svc.CreateDeal(ctx, crm.Deal{
		PipelineID: pip.ID,
		StageID:    stProp.ID,
		Title:      "Contrato Anual",
		CompanyID:  comp.ID,
		ValueCents: 1200000, // R$ 12.000,00
	})
	fmt.Printf("Negócio %s | Valor: %s\n", deal.ID, crm.FormatCents(deal.ValueCents, "BRL"))
}
```

### 2. Proposta Comercial com Renderização HTML

```go
prop, err := svc.CreateProposal(ctx, crm.Proposal{
	DealID: deal.ID,
	Items: []crm.ProposalItem{
		{Description: "Licença Anual", Quantity: 1, UnitPriceCents: 1200000},
	},
})
if err != nil {
	return err
}
htmlDoc, err := crm.RenderProposalHTML(prop, &comp, "Promovaweb")
if err != nil {
	return err
}
fmt.Printf("Proposta %s gerada (%d bytes)\n", prop.Number, len(htmlDoc))
```

### 3. Forecast Ponderado e Integração com `runtime/events`

```go
fc, err := svc.GetForecast(ctx, pip.ID)
if err != nil {
	return err
}
fmt.Printf("Forecast ponderado: %s\n", crm.FormatCents(fc.WeightedCents, "BRL"))
```

---

## Persistência SQL, Migrations e Laravel

```go
migrator := db.NewMigrator(database)
if err := migrator.Apply(crm.Migrations()); err != nil {
	return err
}
store, err := crm.NewSQLStore(
	database,
	crm.WithPostgresPlaceholders(true),
)
if err != nil {
	return err
}
svc := crm.NewService(store)
```

Para exportar as migrations para Laravel:

```bash
gosdk migrations export --modules crm --format laravel
```

---

## Referência Completa da API

### Opções de `NewService(store Store, opts ...Option)`

| Opção | Descrição |
| --- | --- |
| `WithEventBus(bus *events.Bus)` | Publica eventos de domínio no barramento. |
| `WithClock(fn func() time.Time)` | Substitui o relógio do sistema em testes. |
| `WithIDGenerator(fn func() string)` | Substitui o gerador de IDs. |

### Opções de `NewSQLStore(db *sql.DB, opts ...SQLOption)`

| Opção | Descrição |
| --- | --- |
| `WithPostgresPlaceholders(enabled bool)` | Usa placeholders `$1, $2, ...` para PostgreSQL. |

### Entidades e Métodos Principais

- **Empresas:** `CreateCompany`, `GetCompany`, `UpdateCompany`, `ListCompanies`.
- **Contatos:** `CreateContact`, `GetContact`, `UpdateContact`, `ListContacts`.
- **Pipelines e Estágios:** `CreatePipeline`, `AddStage`, `ListPipelines`.
- **Negócios (`Deal`):** `CreateDeal`, `MoveDeal`, `CloneDeal`, `GetDeal`, `ListDeals`.
- **Propostas:** `CreateProposal`, `RenderProposalHTML`, `FormatCents`.
- **Analytics:** `GetForecast`.

### Constantes de Estágio

- `StageOpen`: estágio aberto em andamento.
- `StageWon`: negócio ganho.
- `StageLost`: negócio perdido.

---

## Testes Offline

```bash
cd modules/crm && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.
