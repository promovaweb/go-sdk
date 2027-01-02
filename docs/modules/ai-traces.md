# Módulo `ai/traces` — Observabilidade, Custos e Auditoria de IA

O módulo `github.com/promovaweb/go-sdk/ai/traces` (pacote `traces`) entrega observabilidade multi-tenant *fail-closed* para chamadas de modelos de linguagem, streaming com TTFT, estimativa de custos em `int64` micro-cents e auditoria de chamadas de ferramentas.

## Por que `int64` micro-cents?

Valores monetários nunca usam ponto flutuante (`float64`) neste módulo. Cada unidade representa `1` micro-centavo (`1 USD = 100 cents = 100_000_000 micro-cents`). Isso garante soma determinística, zero erro de arredondamento binário e agregação direta no SQL com `BIGINT`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/traces
```

Dependências internas:

- `github.com/promovaweb/go-sdk/ai`
- `github.com/promovaweb/go-sdk/core/identity`
- `github.com/promovaweb/go-sdk/core/tenant`

## Fluxo de Rastreamento

1. O contexto HTTP/worker recebe `tenant.WithContext` e opcionalmente `identity.WithContext`.
2. O chamador anexa `ActorID`, `AgentID`, `SessionID` e `Metadata` via `traces.WithTraceMeta`.
3. `TracedProvider` intercepta `Chat` e `Stream`:
   - mede `Latency` total e `TTFT` (no primeiro chunk de `Stream`);
   - contabiliza `InputTokens`, `OutputTokens`, `CachedInputTokens` e `TotalTokens`;
   - estima `CostMicroCents` via `PricingTable` (ou preserva `resp.Usage.CostMicroCents` quando já preenchido);
   - aplica redação e truncamento nos previews de prompt e resposta;
   - grava o `TraceRecord` no `Service` respeitando `tenant.Require(ctx)`.
4. Chamadas a conectores ou tools MCP são gravadas com `Service.RecordToolCall`.
5. Dashboards consultam `Service.GetUsageSummary` para obter totais, taxa de erro em basis points (`ErrorRateBps`, de `0` a `10000`), latência média, P95 e quebras por modelo, agente e ator.

## Configurando `PricingTable`

```go
pricing := traces.DefaultPricingTable()
pricing.Set(traces.ModelPrice{
    Provider:         "openai",
    Model:            "gpt-4o",
    InputPer1M:       250_000_000,
    OutputPer1M:      1_000_000_000,
    CachedInputPer1M: 125_000_000,
})
cost := pricing.EstimateCost("openai", "gpt-4o", 1000, 500, 200)
```

Provedores locais como `ollama` sempre retornam custo `0`, mesmo para modelos não listados previamente.

## Persistência com `SQLStore` e Migrations

O módulo expõe `traces.Migrations() fs.FS` com o arquivo `0001_create_traces_tables.sql`, contendo as tabelas `ai_traces` e `ai_tool_call_logs`:

```go
ddl, err := fs.ReadFile(traces.Migrations(), "0001_create_traces_tables.sql")
if err != nil {
    return err
}
if _, err := db.ExecContext(ctx, string(ddl)); err != nil {
    return err
}

// SQLite / MySQL / padrão '?'
store, err := traces.NewSQLStore(db)

// PostgreSQL '$1, $2, ...'
pgStore, err := traces.NewSQLStore(db, traces.WithPostgresPlaceholders())
```

## Exemplo Completo de Serviço e Dashboard

```go
store := traces.NewMemoryStore()
svc := traces.NewService(store)

tp, err := traces.NewTracedProvider(
    baseProvider,
    svc,
    traces.WithPricingTable(traces.DefaultPricingTable()),
    traces.WithPreviewMaxChars(300),
    traces.WithRedactor(func(s string) string {
        return strings.ReplaceAll(s, "secret", "[REDACTED]")
    }),
)
if err != nil {
    return err
}

ctx := tenant.MustWithTenant(context.Background(), "t1")
ctx = traces.WithTraceMeta(ctx, traces.TraceMeta{ActorID: "u1", AgentID: "a1", SessionID: "s1"})

_, err = tp.Chat(ctx, ai.ChatRequest{
    Model:    "gpt-4o-mini",
    Messages: []ai.Message{ai.UserMessage("Olá!")},
})
if err != nil {
    return err
}

summary, err := svc.GetUsageSummary(ctx, traces.SummaryFilter{AgentID: "a1"})
if err != nil {
    return err
}
_ = summary
```

## Isolamento Multi-Tenant *Fail-Closed*

Todas as operações de `Service` exigem tenant válido no contexto via `tenant.Require(ctx)`. Sem tenant, a operação falha imediatamente e nenhum dado é gravado ou exposto. Consultas por ID de outro tenant retornam `traces.ErrNotFound`.

## Validação Offline

```bash
go vet ./...
go test -race -v ./...
```
