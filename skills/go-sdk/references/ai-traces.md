# Referência: `ai/traces`

Pacote: `github.com/promovaweb/go-sdk/ai/traces` (`package traces`).

## Objetivo

Observabilidade multi-tenant *fail-closed* para provedores `ai.Provider` e `ai.StreamProvider`, tabela de preços e estimativa de custos em `int64` micro-cents (nunca `float64`), auditoria de chamadas de ferramentas (`ToolCallLog`) e agregações para dashboards (`UsageSummary`).

## Regras Obrigatórias

- Custos sempre em `int64` micro-cents (`1 USD = 100 cents = 100_000_000 micro-cents`).
- Nunca usar `float64` para valores monetários.
- Toda operação do `Service` exige `tenant.Require(ctx)` (*fail-closed*).
- Zero dependências externas, zero `replace` no `go.mod` e zero CGO.

## Principais Tipos e Construtores

- `TraceStatus`: `StatusOK`, `StatusError`.
- `TraceMeta`: `WithTraceMeta(ctx, TraceMeta)` e `TraceMetaFromContext(ctx)`.
- `TraceRecord`: registro completo da chamada ao modelo (`CostMicroCents int64`, `TTFT`, `Latency`, `ToolCalls`, previews e metadados).
- `ToolCallLog`: auditoria de chamadas MCP e conectores (`Connector`, `ToolName`, `Status`, `Duration`, `RequestRedacted`, `ResponsePreview`, `ErrorMessage`).
- `UsageSummary`: `TotalCalls`, `ErrorCalls`, `ErrorRateBps`, `TotalInputTokens`, `TotalOutputTokens`, `TotalTokens`, `TotalCostMicroCents`, `AvgLatency`, `P95Latency`, `ByModel`, `ByAgent`, `ByActor`.
- `PricingTable`: `NewPricingTable()`, `DefaultPricingTable()`, `Set(ModelPrice)`, `Lookup(provider, model)`, `EstimateCost(provider, model, input, output, cached) int64`.
- `TracedProvider`: `NewTracedProvider(inner, service, opts...)` com `WithPricingTable`, `WithRedactor`, `WithPreviewMaxChars`, `WithClock`, `WithOnTrace`.
- `Service`: `NewService(store, opts...)` com `RecordTrace`, `GetTrace`, `ListTraces`, `RecordToolCall`, `ListToolCalls`, `GetUsageSummary`.
- `Store`: `MemoryStore` (`NewMemoryStore()`) e `SQLStore` (`NewSQLStore(db, WithPostgresPlaceholders())`).
- `Migrations() fs.FS`: retorna `0001_create_traces_tables.sql` (`ai_traces` e `ai_tool_call_logs`).

## Erros Sentinela

- `ErrNotFound`
- `ErrNilProvider`
- `ErrNilDB`
- `ErrInvalidInput`

## Snippet Rápido

```go
store := traces.NewMemoryStore()
svc := traces.NewService(store)

tp, err := traces.NewTracedProvider(
    baseProvider,
    svc,
    traces.WithPricingTable(traces.DefaultPricingTable()),
    traces.WithPreviewMaxChars(200),
)
if err != nil {
    return err
}

ctx := tenant.MustWithTenant(context.Background(), "ten-1")
ctx = traces.WithTraceMeta(ctx, traces.TraceMeta{AgentID: "agt-1", SessionID: "ses-1"})

_, err = tp.Chat(ctx, ai.ChatRequest{
    Model:    "gpt-4o-mini",
    Messages: []ai.Message{ai.UserMessage("Oi")},
})
```

## Validação

```bash
go vet ./...
go test -race -v ./...
```
