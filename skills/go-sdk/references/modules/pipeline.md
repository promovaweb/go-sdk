# Referência: `modules/pipeline`

Funis comerciais e operacionais multi-tenant com estágios, probabilidades (0..100), oportunidades (`Deal`), histórico de transições com ator e resumo ponderado em centavos (`int64`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/pipeline
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/pipeline`
- **Dependências internas:** `core/identity`, `core/tenant`

## Quando usar e integrações

Use quando precisar de um funil leve e focado (sem empresas, propostas ou Timeline 360). Para CRM completo, prefira `modules/crm`.

- **`core/identity`**: registra automaticamente o ator em cada `Transition` de `History`.
- **`infra/db`**: aplique `pipeline.Migrations()` antes de instanciar `NewSQLStore`.

## Exemplo completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/pipeline"
)

func main() {
	svc := pipeline.NewService(pipeline.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_1", Type: "user"})

	pip, err := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{
		Name:     "Vendas",
		Currency: "BRL",
	})
	if err != nil {
		log.Fatal(err)
	}

	s1, err := svc.AddStage(ctx, pipeline.AddStageInput{
		PipelineID:  pip.ID,
		Name:        "Proposta",
		Position:    1,
		Probability: 60,
	})
	if err != nil {
		log.Fatal(err)
	}

	dl, err := svc.CreateDeal(ctx, pipeline.CreateDealInput{
		PipelineID: pip.ID,
		StageID:    s1.ID,
		Title:      "Contrato Anual",
		ValueCents: 1000000,
	})
	if err != nil {
		log.Fatal(err)
	}

	sum, err := svc.Summary(ctx, pip.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dl.ID, sum.WeightedValueCents)
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewService(store Store, opts ...Option) *Service` (cria `NewMemoryStore()` se `store == nil`) com `WithClock(fn func() time.Time)` e `WithIDGenerator(fn func(prefix string) string)`.
- **Tipos:** `Pipeline`, `Stage`, `Deal` (`Clone()`), `Transition`, `CreatePipelineInput`, `AddStageInput`, `CreateDealInput`.
- **Métodos de `Service`:**
  - `CreatePipeline(ctx, CreatePipelineInput)`: moeda padrão `"BRL"`.
  - `AddStage(ctx, AddStageInput)`: valida `Position >= 0` e `Probability` entre `0` e `100`.
  - `CreateDeal(ctx, CreateDealInput)`: exige `ValueCents >= 0`.
  - `MoveStage(ctx, dealID, toStageID, note)`: valida mesmo funil e registra `Transition` com ator.
  - `Win(ctx, dealID, note)` / `Lose(ctx, dealID, reason)`: fecham o deal e gravam `ClosedAt`.
  - `Summary(ctx, pipelineID)`: calcula `OpenCount`, `WonCount`, `LostCount`, `OpenValueCents`, `WeightedValueCents`, `WonValueCents` e `ByStage` com aritmética inteira `(ValueCents * int64(Probability)) / 100`.
- **Armazenamento:** `NewMemoryStore()` (thread-safe, isolado por `TenantID`) e `NewSQLStore(db, opts...)`.

## Erros sentinela

- `tenant.ErrMissingTenant`
- `pipeline.ErrInvalidName`
- `pipeline.ErrInvalidPosition`
- `pipeline.ErrInvalidProbability`
- `pipeline.ErrDealClosed`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, pipeline.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := pipeline.NewSQLStore(sqlDB)
if err != nil {
	return err
}
svc := pipeline.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules pipeline --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/pipeline/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/pipeline.md`
