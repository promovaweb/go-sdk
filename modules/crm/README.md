# `modules/crm`: Suíte Comercial Headless Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/crm.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/crm)

O módulo `modules/crm` fornece uma suíte completa de CRM comercial headless em modo fail-closed multi-tenant: empresas e contatos, pipelines e estágios (com `RottenDays`), negócios (`Deal`) com vínculo a conversas de chat (`ConversationIDs`) e movimentação/clonagem entre funis, propostas comerciais com numeração sequencial (`PROP-AAAA-00001`) e renderização HTML pronta para PDF (`infra/pdf`), atividades comerciais, timeline 360 customizável e forecast/analytics comercial.

Todos os valores monetários são representados exclusivamente em `int64` centavos.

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/crm
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/crm`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `core/identity`, `core/tenant` e `runtime/events` (zero dependências externas).

---

## Exemplo Completo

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

	svc := crm.NewService(
		crm.NewMemoryStore(),
		crm.WithEventBus(bus),
	)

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
	pip, _ := svc.CreatePipeline(ctx, crm.Pipeline{Name: "Vendas", Currency: "BRL", IsDefault: true})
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

	prop, _ := svc.CreateProposal(ctx, crm.Proposal{
		DealID: deal.ID,
		Items: []crm.ProposalItem{
			{Description: "Licença Anual", Quantity: 1, UnitPriceCents: 1200000},
		},
	})
	htmlDoc, _ := crm.RenderProposalHTML(prop, &comp, "Promovaweb")
	fc, _ := svc.GetForecast(ctx, pip.ID)

	fmt.Printf("Proposta %s | Forecast ponderado: %s | HTML: %d bytes\n",
		prop.Number, crm.FormatCents(fc.WeightedCents, "BRL"), len(htmlDoc))
}
```

## Persistência e Migrations

- `crm.NewMemoryStore()`: store em memória thread-safe com numeração sequencial `PROP-AAAA-00001`.
- `crm.NewSQLStore(db, crm.WithPostgresPlaceholders(true))`: persistência sobre `*sql.DB` (PostgreSQL ou SQLite, zero CGO).
- `crm.Migrations() fs.FS`: migrations SQL embarcadas via `//go:embed`, prontas para `infra/db.Migrator`.

## Licença

MIT
