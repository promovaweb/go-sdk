# Módulo `modules/crm`

O módulo `github.com/promovaweb/go-sdk/modules/crm` implementa uma suíte completa de CRM comercial headless multi-tenant em modo fail-closed, cobrindo empresas, pipelines, negócios (deals), propostas comerciais com HTML pronto para PDF, atividades, Timeline 360 e forecast/analytics em `int64` centavos.

## Visão Geral e Casos de Uso

Escolha `modules/crm` quando sua aplicação precisar de:

- **CRM B2B ou B2C headless**: gerencie empresas (`Company`), contatos vinculados (`LinkContact`), pipelines e estágios.
- **Ciclo completo de negócios (deals)**: movimente estágios, transfira ou clone entre pipelines (`MoveToPipeline`, `CloneToPipeline`), identifique deals parados (`ListRottenDeals`) e audite transições (`ListStageTransitions`).
- **Propostas comerciais**: gere propostas numeradas (`PROP-AAAA-00001`), envie, registre visualizações, aceite/rejeite e renderize HTML (`RenderProposalHTML`).
- **Timeline 360 omnichannel**: una eventos de empresa, contato, deal e conversas de chat (`LinkConversation`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/crm
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/crm`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` exigem tenant válido via `tenant.Require(ctx)`.
- **Precisão monetária em `int64`**: todos os valores de deals, itens de proposta, descontos, totais e forecast usam `int64` centavos, sem `float64`.
- **SQL pronto para produção**: `Migrations() fs.FS` embarcado e `SQLStore` sobre `*sql.DB` compatível com PostgreSQL e SQLite sem CGO.

## Exemplos Completos de Código

### 1. Setup básico com empresa, pipeline e deal

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/crm"
)

func main() {
	svc := crm.NewService(crm.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	comp, err := svc.CreateCompany(ctx, crm.Company{Name: "Acme Corp"})
	if err != nil {
		log.Fatal(err)
	}

	pip, err := svc.CreatePipeline(ctx, crm.Pipeline{Name: "Vendas B2B"})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(comp.ID, pip.ID)
}
```

### 2. Forecast e analytics do pipeline

```go
forecast, err := svc.GetForecast(ctx, pip.ID)
if err != nil {
	return err
}

analytics, err := svc.GetPipelineAnalytics(ctx, pip.ID)
if err != nil {
	return err
}
_ = forecast
_ = analytics
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/crm"
)

func setupCRMSQL(ctx context.Context, sqlDB *sql.DB) (*crm.Service, error) {
	migrator := db.NewMigrator(sqlDB, crm.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := crm.NewSQLStore(sqlDB, crm.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return crm.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules crm --format laravel
```

## Referência Completa da API

- **Empresas:**
  - `CreateCompany`, `GetCompany`, `UpdateCompany`, `ListCompanies`, `LinkContact`.
- **Pipelines e Estágios:**
  - `CreatePipeline`, `AddStage`, `ListPipelines`.
- **Negócios (Deals):**
  - `CreateDeal`, `GetDeal`, `UpdateDeal`, `ListDeals`, `LinkConversation`, `MoveStage`, `MoveToPipeline`, `CloneToPipeline`, `MarkWon`, `MarkLost`, `ListRottenDeals`, `ListStageTransitions`.
- **Propostas:**
  - `CreateProposal` (`PROP-AAAA-00001`), `SendProposal`, `RecordProposalView`, `AcceptProposal`, `RejectProposal`, `ListProposals`, `RenderProposalHTML`.
- **Atividades Comerciais:**
  - `CreateActivity`, `CompleteActivity`, `ListActivities`.
- **Timeline 360:**
  - `RecordEvent`, `GetTimeline`.
- **Forecast e Analytics:**
  - `GetForecast`, `GetPipelineAnalytics`.
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Testes Offline

```bash
cd modules/crm && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/crm/README.md)
- [Código-fonte](../../modules/crm/)
