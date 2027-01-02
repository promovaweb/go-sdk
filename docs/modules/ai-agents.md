# `ai/agents` — Runtime de Agentes de IA v2 (Streaming, SQL, Compactação, Budget e Multimídia)

## Visão Geral e Casos de Uso

O pacote `ai/agents` orquestra agentes de IA sobre qualquer `ai.Provider`, evoluído na v2 (100% retrocompatível) com 6 pilares de produção:

1. **Streaming em Tempo Real (`RunStream`) + `runtime/events`:** eventos estruturados (`thinking`, `tool_call`, `tool_result`, `delta`, `handoff`, `done`, `error`) com bridge opcional para `events.Bus` / `SSEHandler`.
2. **Persistência SQL + `Migrations() fs.FS`:** `SQLSessionStore` sobre `*sql.DB` (zero CGO, `WithPostgresPlaceholders()`) e migrations embutidas (`agent_definitions`, `agent_sessions`, `agent_messages`).
3. **Compactação Automática de Contexto:** `ContextCompactor` + `SummaryCompactor` + `WithContextCompaction(maxTokens, keepRecent, compactor)`.
4. **Budget Guard:** `MaxCostMicroCents`, `MaxTokens`, `ErrBudgetExceeded` e `WithBudgetChecker(fn)`.
5. **Pré-processamento Multimodal:** `RunRequest.Attachments` (`InputAttachment`) + `WithAttachmentProcessor(AttachmentProcessor)`.
6. **Lifecycle Hooks:** `RunHooks` (`BeforeModel`, `AfterModel`, `BeforeTool`, `AfterTool`, `OnError`) via `WithRunHooks`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/agents
```

Dependências internas:

- `github.com/promovaweb/go-sdk/ai`
- `github.com/promovaweb/go-sdk/core/identity`
- `github.com/promovaweb/go-sdk/core/tenant`
- `github.com/promovaweb/go-sdk/runtime/events`
- `github.com/promovaweb/go-sdk/runtime/mcp`

## Exemplo Completo (v2)

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	mock := ai.NewMockProvider("mock").WithResponses(
		ai.ChatResponse{
			Message: ai.AssistantMessage("Pronto!"),
			Usage:   ai.Usage{TotalTokens: 20, CostMicroCents: 40},
		},
	)

	runner := agents.NewRunner(
		mock,
		agents.WithEventBus(bus),
		agents.WithSessionStore(agents.NewMemorySessionStore(agents.DefaultMaxSessionMessages)),
		agents.WithContextCompaction(4096, 6, agents.NewSummaryCompactor(mock, "")),
		agents.WithAttachmentProcessor(agents.DefaultAttachmentProcessor{}),
	)

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:                "support-bot",
		SystemPrompt:      "Você ajuda clientes da ACME.",
		MaxSteps:          5,
		MaxCostMicroCents: 1000,
		Active:            true,
	})

	ch, err := runner.RunStream(ctx, agents.RunRequest{
		AgentID:   "support-bot",
		SessionID: "sess-1",
		Input:     "Olá!",
	})
	if err != nil {
		panic(err)
	}
	for ev := range ch {
		fmt.Println(ev.Kind, ev.Delta)
	}
}
```

## Referência da API

### Opções de `Runner`

- `WithKnowledgeSearcher(fn KnowledgeSearcher)`
- `WithPermissionChecker(fn PermissionChecker)`
- `WithUsageHook(fn UsageHook)`
- `WithSessionStore(store SessionStore)`
- `WithClock(clock func() time.Time)`
- `WithEventBus(bus *events.Bus)`
- `WithContextCompaction(maxTokens int64, keepRecent int, compactor ContextCompactor)`
- `WithBudgetChecker(fn BudgetChecker)`
- `WithAttachmentProcessor(p AttachmentProcessor)`
- `WithRunHooks(hooks RunHooks)`

### Persistência e Migrations

- `Migrations() fs.FS` — retorna `0001_create_agents_tables.sql`.
- `NewSQLSessionStore(db *sql.DB, opts ...SQLStoreOption) *SQLSessionStore` — com `WithPostgresPlaceholders()` e `WithSQLClock(...)`.
- `NewMemorySessionStore(maxMessages int) *MemorySessionStore`.

## Testes Offline

```bash
cd ai/agents && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
