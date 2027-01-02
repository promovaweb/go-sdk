# Usar `modules/pipeline`

O módulo `github.com/promovaweb/go-sdk/modules/pipeline` fornece funis comerciais e operacionais multi-tenant com estágios, probabilidades, oportunidades (`Deal`), histórico de transições e resumo ponderado em centavos (`int64`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/pipeline
```

## Serviço (`Service`)

- Crie o serviço com `pipeline.NewService(store, opts...)` (usa `NewMemoryStore()` se `store == nil`).
- Opções: `WithClock`, `WithIDGenerator`.
- Todas as operações exigem tenant válido no `ctx` via `tenant.FromContext(ctx)` (fail-closed, retorna `tenant.ErrMissingTenant`).
- `CreatePipeline(ctx, CreatePipelineInput)` cria o funil com moeda padrão `"BRL"`.
- `AddStage(ctx, AddStageInput)` adiciona estágio validando `Position >= 0` e `Probability` entre `0` e `100`.
- `CreateDeal(ctx, CreateDealInput)` cria deal aberto com `ValueCents >= 0` (nunca use `float64` para dinheiro).
- `MoveStage(ctx, dealID, toStageID, note)` valida que o estágio pertence ao mesmo funil, registra `Transition` com `identity.FromContext(ctx)` em `History` e retorna `ErrDealClosed` se o deal já estiver fechado.
- `Win(ctx, dealID, note)` e `Lose(ctx, dealID, reason)` fecham o deal, gravam `ClosedAt` e registram a transição; retornam `ErrDealClosed` se já fechado.
- `Summary(ctx, pipelineID)` calcula `OpenCount`, `WonCount`, `LostCount`, `OpenValueCents`, `WeightedValueCents`, `WonValueCents` e `ByStage` usando aritmética inteira exata: `(ValueCents * int64(Probability)) / 100`.

## Armazenamento (`Store` + `MemoryStore`)

- `pipeline.NewMemoryStore()` fornece persistência em memória thread-safe, isolada por `TenantID` e com cópia defensiva via `Deal.Clone()`.

## Verificação

```bash
cd modules/pipeline && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
