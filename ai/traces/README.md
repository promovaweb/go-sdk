# `ai/traces`: Observabilidade, `PricingTable` e Auditoria de Custos de IA em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/traces.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/traces)

O pacote `traces` (`github.com/promovaweb/go-sdk/ai/traces`) fornece observabilidade multi-tenant *fail-closed* para chamadas de modelos de linguagem em Go. Ele combina middleware sobre `ai.Provider` e `ai.StreamProvider`, tabela de preços com cálculo de custos 100% em inteiros (`int64` micro-cents), auditoria de chamadas de ferramentas (`ToolCallLog`), agregações para dashboards (`UsageSummary`) e persistência SQL sem CGO com migrations embutidas.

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/traces
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/traces`
- **Pacote Go:** `traces`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`ai`, `core/identity`, `core/tenant`). Zero dependências externas, zero `replace` e zero CGO.

---

## Arquitetura do Módulo

O `ai/traces` foi projetado em cinco blocos independentes que se compõem com facilidade:

1. **Domínio e Contexto (`types.go`):**
   - `TraceStatus` (`StatusOK` e `StatusError`).
   - `TraceMeta` injetado via `WithTraceMeta` e lido via `TraceMetaFromContext`.
   - `TraceRecord` com tokens, `CostMicroCents` em `int64`, `TTFT`, `Latency`, previews e metadados.
   - `ToolCallLog` para auditoria de chamadas MCP e conectores externos.
2. **Tabela de Preços (`pricing.go`):**
   - `PricingTable` thread-safe com `DefaultPricingTable()` (OpenAI, Anthropic, Gemini e Ollama = 0).
   - `EstimateCost` usa apenas aritmética inteira `int64` em micro-cents por 1 milhão de tokens (`1 USD = 100 cents = 100_000_000 micro-cents`).
   - Suporte nativo a tokens de entrada em cache (`CachedInputPer1M`).
3. **Middleware de Provedor (`provider.go`):**
   - `TracedProvider` implementa `ai.Provider` e `ai.StreamProvider`.
   - Captura latência total, TTFT real no primeiro chunk de streaming, tokens, custo estimado, status e erros.
   - Permite redigir e truncar previews de prompt e resposta antes da persistência.
4. **Serviço Multi-Tenant (`service.go`):**
   - Isolamento *fail-closed* usando `tenant.Require(ctx)` em todas as operações.
   - Resolve `ActorID` automaticamente por `TraceRecord`, `TraceMeta` ou `identity.FromContext(ctx)`.
   - `GetUsageSummary` consolida totais, `ErrorRateBps` (0..10000), latência média, P95 e agrupamentos por modelo, agente e ator.
5. **Persistência e Migrations (`store.go`, `sql_store.go`, `migrations.go`):**
   - Interface `Store` com `MemoryStore` thread-safe em RAM.
   - `SQLStore` sobre `*sql.DB` com suporte a placeholders `?` (padrão) e `$1` (`WithPostgresPlaceholders()`).
   - `Migrations() fs.FS` embutido via `//go:embed migrations/*.sql`.

---

## Exemplo 1: Middleware `TracedProvider` com Redator e `PricingTable`

```go
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/traces"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func wrapProvider(base ai.Provider) (*traces.TracedProvider, *traces.Service, error) {
	store := traces.NewMemoryStore()
	svc := traces.NewService(store)

	pricing := traces.DefaultPricingTable()
	pricing.Set(traces.ModelPrice{
		Provider:         "openai",
		Model:            "gpt-4o-mini",
		InputPer1M:       15_000_000,
		OutputPer1M:      60_000_000,
		CachedInputPer1M: 7_500_000,
	})

	tp, err := traces.NewTracedProvider(
		base,
		svc,
		traces.WithPricingTable(pricing),
		traces.WithPreviewMaxChars(240),
		traces.WithRedactor(func(s string) string {
			return strings.ReplaceAll(s, "Bearer ", "[REDACTED] ")
		}),
		traces.WithOnTrace(func(_ context.Context, rec traces.TraceRecord) {
			fmt.Printf("trace=%s model=%s cost_micro_cents=%d latency=%s\n",
				rec.ID, rec.Model, rec.CostMicroCents, rec.Latency)
		}),
	)
	return tp, svc, err
}

func runChat(tp *traces.TracedProvider) error {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = traces.WithTraceMeta(ctx, traces.TraceMeta{
		ActorID:   "usr-42",
		AgentID:   "agente-suporte",
		SessionID: "sessao-01",
		Metadata:  map[string]string{"canal": "whatsapp"},
	})

	_, err := tp.Chat(ctx, ai.ChatRequest{
		Model:    "gpt-4o-mini",
		Messages: []ai.Message{ai.UserMessage("Resuma o pedido 1234.")},
	})
	return err
}
```

---

## Exemplo 2: Streaming com Medição de TTFT Real

Quando o provedor encapsulado implementa `ai.StreamProvider`, `TracedProvider.Stream` mede o `TTFT` (Time-To-First-Token) no momento em que o primeiro chunk chega e persiste o `TraceRecord` assim que o canal é encerrado:

```go
func runStream(ctx context.Context, tp *traces.TracedProvider) (string, error) {
	ch, err := tp.Stream(ctx, ai.ChatRequest{
		Model:    "gpt-4o-mini",
		Messages: []ai.Message{ai.UserMessage("Escreva uma saudação curta.")},
	})
	if err != nil {
		return "", err
	}

	var out strings.Builder
	for chunk := range ch {
		if chunk.Err != nil {
			return out.String(), chunk.Err
		}
		out.WriteString(chunk.Delta)
	}
	return out.String(), nil
}
```

---

## Exemplo 3: Auditoria de Tools e Resumo para Dashboards

```go
func auditAndSummarize(ctx context.Context, svc *traces.Service) error {
	_, err := svc.RecordToolCall(ctx, traces.ToolCallLog{
		TraceID:         "trc_abc123",
		AgentID:         "agente-suporte",
		Connector:       "crm",
		ToolName:        "buscar_cliente",
		Status:          traces.StatusOK,
		RequestRedacted: `{"email":"[REDACTED]"}`,
		ResponsePreview: `{"status":"ativo"}`,
	})
	if err != nil {
		return err
	}

	summary, err := svc.GetUsageSummary(ctx, traces.SummaryFilter{
		AgentID: "agente-suporte",
	})
	if err != nil {
		return err
	}

	fmt.Printf("calls=%d errors=%d bps=%d cost_micro_cents=%d avg=%s p95=%s\n",
		summary.TotalCalls,
		summary.ErrorCalls,
		summary.ErrorRateBps,
		summary.TotalCostMicroCents,
		summary.AvgLatency,
		summary.P95Latency,
	)
	return nil
}
```

---

## Referência da API

### Preços (`PricingTable`)

- `NewPricingTable() *PricingTable` — cria uma tabela vazia thread-safe.
- `DefaultPricingTable() *PricingTable` — carrega valores iniciais de referência para OpenAI, Anthropic, Gemini e Ollama (`0`).
- `(pt *PricingTable) Set(price ModelPrice)` — adiciona ou atualiza um modelo.
- `(pt *PricingTable) Lookup(provider, model string) (ModelPrice, bool)` — consulta o preço exato; para `ollama`, retorna custo zero mesmo sem cadastro explícito.
- `(pt *PricingTable) EstimateCost(provider, model string, inputTokens, outputTokens, cachedInputTokens int64) int64` — calcula o custo em micro-cents inteiros usando apenas `int64`.

### Middleware (`TracedProvider`)

- `NewTracedProvider(inner ai.Provider, service *Service, opts ...ProviderOption) (*TracedProvider, error)`
- Opções disponíveis:
  - `WithPricingTable(*PricingTable)`
  - `WithRedactor(func(string) string)`
  - `WithPreviewMaxChars(int)`
  - `WithClock(func() time.Time)`
  - `WithOnTrace(func(context.Context, TraceRecord))`

### Serviço (`Service`)

- `NewService(store Store, opts ...ServiceOption) *Service`
- `RecordTrace(ctx, TraceRecord) (TraceRecord, error)`
- `GetTrace(ctx, id string) (TraceRecord, error)`
- `ListTraces(ctx, TraceFilter) ([]TraceRecord, error)`
- `RecordToolCall(ctx, ToolCallLog) (ToolCallLog, error)`
- `ListToolCalls(ctx, ToolCallFilter) ([]ToolCallLog, error)`
- `GetUsageSummary(ctx, SummaryFilter) (UsageSummary, error)`

### Erros Sentinela

- `ErrNotFound` — registro ausente no tenant atual.
- `ErrNilProvider` — `inner` nulo em `NewTracedProvider`.
- `ErrNilDB` — `*sql.DB` nulo em `NewSQLStore`.
- `ErrInvalidInput` — campos obrigatórios vazios (`TenantID` ou `ID`).

---

## Migrations SQL (`Migrations() fs.FS` + `SQLStore`)

O módulo embute o DDL em `migrations/0001_create_traces_tables.sql` e expõe `Migrations() fs.FS` para integração com qualquer migrador Go:

```go
mfs := traces.Migrations()
ddl, err := fs.ReadFile(mfs, "0001_create_traces_tables.sql")
if err != nil {
	return err
}
if _, err := db.ExecContext(ctx, string(ddl)); err != nil {
	return err
}

// Padrão: placeholders "?"
store, err := traces.NewSQLStore(db)

// Para PostgreSQL: placeholders "$1, $2, ..."
pgStore, err := traces.NewSQLStore(db, traces.WithPostgresPlaceholders())
```

Tabelas criadas:

- `ai_traces` — histórico de chamadas com `tenant_id NOT NULL`, tokens, `cost_micro_cents`, `ttft_ns`, `latency_ns` e índices compostos por `(tenant_id, created_at DESC)`, `(tenant_id, agent_id, created_at DESC)`, `(tenant_id, actor_id, created_at DESC)` e `(tenant_id, provider, model, created_at DESC)`.
- `ai_tool_call_logs` — trilha de auditoria de chamadas a tools MCP e conectores com `tenant_id NOT NULL` e índices por tenant, agente e `trace_id`.

---

## Testes Offline

A suíte é 100% offline, sem rede, sem CGO e sem dependências externas:

```bash
go vet ./...
go test -race -v ./...
```

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.
