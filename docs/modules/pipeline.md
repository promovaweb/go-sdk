# Módulo `modules/pipeline`

O módulo `github.com/promovaweb/go-sdk/modules/pipeline` implementa funis comerciais e operacionais multi-tenant em Go, com estágios ordenados, probabilidades de conversão, histórico auditável de transições e métricas ponderadas em centavos (`int64`).

## Visão Geral e Casos de Uso

Escolha `modules/pipeline` quando sua aplicação precisar de:

- **Funil comercial estruturado**: estágios ordenados com `Probability` (`0..100`) e moeda configurável (`Currency`).
- **Previsão exata em centavos**: todo valor monetário é `int64` (`ValueCents`), usando aritmética inteira `(ValueCents * int64(Probability)) / 100`.
- **Histórico imutável de transições**: cada movimentação de estágio ou fechamento grava `FromStageID`, `ToStageID`, `ActorID`, `Note` e `MovedAt`.
- **Proteção de deals fechados**: oportunidades `StatusWon` ou `StatusLost` recusam alterações posteriores com `ErrDealClosed`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/pipeline
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/pipeline`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity` e `core/tenant`

## Arquitetura e Segurança

- **Fail-closed sem tenant**: todas as operações do `Service` exigem tenant válido no contexto via `tenant.FromContext(ctx)`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Isolamento no `Store`**: `MemoryStore` particiona pipelines, estágios e deals por `TenantID` validado e retorna cópias defensivas (`Deal.Clone()`).
- **Rastreabilidade de ator**: `MoveStage`, `Win` e `Lose` leem `identity.FromContext(ctx)` e registram o `ActorID` na `Transition`.
- **Valores em `int64` centavos**: zero uso de `float64` em cálculos financeiros.
- **Imutabilidade pós-fechamento**: deals encerrados retornam `ErrDealClosed` em tentativas de movimentação.

## Exemplos Completos de Código

### 1. Setup completo de funil e deal

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/pipeline"
)

func main() {
	svc := pipeline.NewService(pipeline.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	pip, err := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{
		Name:     "Comercial",
		Currency: "BRL",
	})
	if err != nil {
		log.Fatal(err)
	}

	s1, _ := svc.AddStage(ctx, pipeline.AddStageInput{
		PipelineID: pip.ID, Name: "Qualificação", Position: 1, Probability: 25,
	})
	s2, _ := svc.AddStage(ctx, pipeline.AddStageInput{
		PipelineID: pip.ID, Name: "Proposta", Position: 2, Probability: 75,
	})

	deal, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID, StageID: s1.ID, Title: "Conta Acme", ValueCents: 100000,
	})
	if err != nil {
		log.Fatal(err)
	}

	deal, err = svc.MoveStage(ctx, deal.ID, s2.ID, "Proposta enviada")
	if err != nil {
		log.Fatal(err)
	}

	summary, err := svc.Summary(ctx, pip.ID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(deal.ID, summary.OpenCount, summary.WeightedValueCents)
}
```

### 2. Encerramento como ganho ou perdido

```go
// Encerrar como ganho
won, err := svc.Win(ctx, deal.ID, "Contrato assinado")
if err != nil {
	return err
}

// Ou encerrar como perdido com motivo
// lost, err := svc.Lose(ctx, deal.ID, "Orçamento congelado")
_ = won
```

### 3. Rastreabilidade automática com `core/identity`

```go
actorCtx := identity.WithActor(ctx, identity.Actor{
	ID:   "usr_sales_1",
	Type: identity.TypeUser,
})

_, err := svc.MoveStage(actorCtx, deal.ID, s2.ID, "Follow-up concluído")
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/pipeline"
)

func setupPipelineSQL(ctx context.Context, sqlDB *sql.DB) (*pipeline.Service, error) {
	migrator := db.NewMigrator(sqlDB, pipeline.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := pipeline.NewSQLStore(sqlDB, pipeline.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return pipeline.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules pipeline --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Pipeline`: `ID`, `TenantID`, `Name`, `Currency`, `CreatedAt`.
  - `Stage`: `ID`, `TenantID`, `PipelineID`, `Name`, `Position`, `Probability`.
  - `Deal`: `StatusOpen`, `StatusWon`, `StatusLost`, `ValueCents`, `OwnerID`, `LostReason`, `ClosedAt`, `History`, `Metadata`, `Clone()`.
  - `Transition`: `FromStageID`, `ToStageID`, `ActorID`, `Note`, `MovedAt`.
  - `Summary` e `StageSummary`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções `Option` (Service):**
  - `WithClock(fn)`: substitui o relógio UTC em testes.
  - `WithIDGenerator(fn)`: substitui o gerador de IDs (`pip_`, `stg_`, `dl_`).
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`.
- **Operações principais do `Service`:**
  - `CreatePipeline`, `AddStage`, `CreateDeal`, `MoveStage`, `Win`, `Lose`, `Summary`.
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`
  - `ErrDealClosed`

## Testes Offline

```bash
cd modules/pipeline && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/pipeline/README.md)
- [Código-fonte](../../modules/pipeline/)
