# Módulo `modules/pipeline`

O módulo `github.com/promovaweb/go-sdk/modules/pipeline` implementa funis comerciais e operacionais multi-tenant em Go, com estágios ordenados, probabilidades de conversão, histórico de transições e métricas ponderadas em centavos (`int64`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/pipeline
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/pipeline`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

---

## Modelo de Dados e Valores Monetários

Todo valor monetário é representado exclusivamente em centavos (`int64`), evitando erros de arredondamento de ponto flutuante (`float64`):

- `Pipeline`: identifica o funil (`ID`, `TenantID`, `Name`, `Currency`, `CreatedAt`).
- `Stage`: define cada etapa do funil (`ID`, `TenantID`, `PipelineID`, `Name`, `Position`, `Probability` entre `0` e `100`).
- `Deal`: representa a oportunidade (`StatusOpen`, `StatusWon`, `StatusLost`), com `ValueCents`, `OwnerID`, `LostReason`, `ClosedAt`, `History` e `Metadata`.
- `Transition`: registra cada mudança de estágio ou fechamento com `FromStageID`, `ToStageID`, `ActorID`, `Note` e `MovedAt`.
- `Summary` e `StageSummary`: consolidam contagens e totais em centavos. O valor ponderado de cada deal aberto usa aritmética inteira exata: `(ValueCents * int64(Probability)) / 100`.

---

## Segurança e Isolamento Multi-Tenant

1. **Fail-closed sem tenant:** todas as operações do `Service` exigem um tenant válido no contexto via `tenant.FromContext(ctx)`. Na ausência de tenant, retornam `tenant.ErrMissingTenant`.
2. **Isolamento no `Store`:** `MemoryStore` particiona pipelines, estágios e deals por `TenantID` validado e retorna cópias defensivas (`Deal.Clone()`).
3. **Rastreabilidade de ator:** `MoveStage`, `Win` e `Lose` leem `identity.FromContext(ctx)` e gravam o `ActorID` na `Transition`.
4. **Imutabilidade após fechamento:** deals com status `StatusWon` ou `StatusLost` recusam novas movimentações ou fechamentos com `ErrDealClosed`.

---

## Fluxo de Uso

```go
svc := pipeline.NewService(pipeline.NewMemoryStore())

pip, _ := svc.CreatePipeline(ctx, pipeline.CreatePipelineInput{
	Name:     "Comercial",
	Currency: "BRL",
})
s1, _ := svc.AddStage(ctx, pipeline.AddStageInput{
	PipelineID: pip.ID, Name: "Qualificação", Position: 1, Probability: 25,
})
s2, _ := svc.AddStage(ctx, pipeline.AddStageInput{
	PipelineID: pip.ID, Name: "Proposta", Position: 2, Probability: 75,
})

deal, _ := svc.CreateDeal(ctx, pipeline.CreateDealInput{
	PipelineID: pip.ID, StageID: s1.ID, Title: "Conta Acme", ValueCents: 100000,
})
deal, _ = svc.MoveStage(ctx, deal.ID, s2.ID, "Proposta enviada")
summary, _ := svc.Summary(ctx, pip.ID)
```

Opções disponíveis em `NewService(store, opts...)`:

- `WithClock(fn)`: substitui o relógio UTC em testes.
- `WithIDGenerator(fn)`: substitui o gerador de IDs (`pip_`, `stg_`, `dl_`).

---

## Testes Offline

Todos os fluxos de `modules/pipeline` rodam 100% offline com `MemoryStore`:

```bash
cd modules/pipeline && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
