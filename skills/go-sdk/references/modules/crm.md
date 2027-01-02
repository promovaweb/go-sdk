# Referência: `modules/crm`

CRM comercial headless multi-tenant em modo fail-closed com empresas, pipelines, estágios (`RottenDays`), deals, propostas com HTML para PDF, atividades, timeline 360 e forecast/analytics em `int64` centavos.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/crm
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/crm`
- **Dependências internas:** `core/identity`, `core/tenant`, `runtime/events`

## Quando usar e integrações

Use para pipelines B2B/B2C, funis de vendas ou onboarding, propostas numeradas (`PROP-AAAA-00001`) e visão 360 de cliente.

- **`modules/chat`**: vincule conversas ao deal com `LinkConversation(ctx, dealID, convID)`.
- **`infra/pdf`**: converta o HTML de `RenderProposalHTML` em PDF.
- **`runtime/events`**: publique eventos `crm.*` em tempo real via `crm.WithEventBus(bus)`.
- **`infra/db`**: aplique `crm.Migrations()` antes de instanciar `NewSQLStore`.

## Exemplo completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/crm"
)

func main() {
	svc := crm.NewService(crm.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_1", Type: "user"})

	comp, err := svc.CreateCompany(ctx, crm.Company{Name: "Acme Corp"})
	if err != nil {
		log.Fatal(err)
	}

	pip, err := svc.CreatePipeline(ctx, crm.Pipeline{Name: "Vendas B2B", Currency: "BRL"})
	if err != nil {
		log.Fatal(err)
	}

	stage, err := svc.AddStage(ctx, crm.Stage{
		PipelineID:  pip.ID,
		Name:        "Qualificação",
		Probability: 30,
		Kind:        crm.StageOpen,
		RottenDays:  7,
	})
	if err != nil {
		log.Fatal(err)
	}

	deal, err := svc.CreateDeal(ctx, crm.Deal{
		PipelineID: pip.ID,
		StageID:    stage.ID,
		CompanyID:  comp.ID,
		Title:      "Plano Enterprise",
		ValueCents: 1500000,
	})
	if err != nil {
		log.Fatal(err)
	}

	forecast, err := svc.GetForecast(ctx, pip.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(deal.ID, forecast)
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewService(store Store, opts ...Option) *Service` com `WithEventBus(bus *events.Bus)` e `WithClock(clock func() time.Time)`. Se `store == nil`, cria `NewMemoryStore()`.
- **Tipos:** `Company`, `Pipeline`, `Stage` (`StageOpen`, `StageWon`, `StageLost`), `Deal` (`DealPriority`: `low`, `medium`, `high`, `urgent`), `ProposalStatus` (`draft`, `sent`, `viewed`, `accepted`, `rejected`, `expired`), `ActivityKind` (`call`, `meeting`, `email`, `whatsapp`, `task`), `SubjectType` (`contact`, `company`, `deal`).
- **Empresas:** `CreateCompany`, `GetCompany`, `UpdateCompany`, `ListCompanies`, `LinkContact`.
- **Pipelines e estágios:** `CreatePipeline`, `AddStage`, `ListPipelines`.
- **Deals:** `CreateDeal`, `GetDeal`, `UpdateDeal`, `ListDeals`, `LinkConversation`, `MoveStage`, `MoveToPipeline`, `CloneToPipeline`, `MarkWon`, `MarkLost`, `ListRottenDeals`, `ListStageTransitions`.
- **Propostas:** `CreateProposal`, `SendProposal`, `RecordProposalView`, `AcceptProposal`, `RejectProposal`, `ListProposals`, `RenderProposalHTML`.
- **Atividades e Timeline 360:** `CreateActivity`, `CompleteActivity`, `ListActivities`, `RecordEvent`, `GetTimeline`.
- **Forecast e analytics:** `GetForecast`, `GetPipelineAnalytics`.

## Eventos e erros sentinela

- **Tópicos:** `crm.company.created`, `crm.company.updated`, `crm.pipeline.created`, `crm.stage.added`, `crm.deal.created`, `crm.deal.updated`, `crm.deal.stage_moved`, `crm.deal.pipeline_moved`, `crm.deal.cloned`, `crm.deal.won`, `crm.deal.lost`, `crm.proposal.created`, `crm.proposal.sent`, `crm.proposal.viewed`, `crm.proposal.accepted`, `crm.proposal.rejected`, `crm.activity.created`, `crm.activity.completed`, `crm.timeline.recorded`.
- **Erros:** `tenant.ErrMissingTenant`, `crm.ErrNotFound`, `crm.ErrInvalidInput`, `crm.ErrInvalidState`, `crm.ErrNilDB`.

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, crm.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := crm.NewSQLStore(sqlDB, crm.WithPostgresPlaceholders())
if err != nil {
	return err
}
svc := crm.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules crm --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/crm/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/crm.md`
