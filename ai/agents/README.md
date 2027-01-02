# `ai/agents`: Motor de Agentes de IA v2 para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/agents.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/agents)

O pacote `agents` (`github.com/promovaweb/go-sdk/ai/agents`) implementa o motor de agentes de IA de produção do `go-sdk` (v2, 100% retrocompatível), combinando prompts de sistema, ferramentas customizadas, servidores MCP em memória (`runtime/mcp`), busca em bases de conhecimento (RAG com citações), streaming em tempo real com bridge para `runtime/events` (SSE/WebSocket), persistência SQL (`SQLSessionStore` + `Migrations() fs.FS`), compactação automática de janela de contexto, Budget Guard por execução e por tenant, pré-processamento multimodal (`InputAttachment`) e Lifecycle Hooks (`RunHooks`).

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
go get github.com/promovaweb/go-sdk/ai/agents
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/agents`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`ai`, `core/identity`, `core/tenant`, `runtime/events`, `runtime/mcp`). Zero dependências externas e zero CGO.

---

## Arquitetura e Os 6 Pilares v2

1. **Streaming em Tempo Real (`RunStream`) + `runtime/events`:**
   - `Runner.RunStream(ctx, RunRequest) (<-chan StreamEvent, error)` emite eventos estruturados (`thinking`, `tool_call`, `tool_result`, `delta`, `handoff`, `done`, `error`).
   - Usa `ai.StreamProvider` nativo quando o provider implementa streaming e faz fallback limpo para `ai.Provider.Chat` quando não implementa.
   - `WithEventBus(bus)` publica automaticamente em `agent.stream.<kind>` no `runtime/events.Bus`, pronto para `events.SSEHandler` ou WebSocket.
2. **Persistência SQL + `Migrations() fs.FS`:**
   - `migrations/0001_create_agents_tables.sql` define `agent_definitions`, `agent_sessions` e `agent_messages` com `tenant_id NOT NULL` e índices compostos (compatível com PostgreSQL, SQLite, MySQL e Cloudflare D1).
   - `SQLSessionStore` implementa `SessionStore` sobre `*sql.DB` puro (`database/sql`, zero CGO) com `WithPostgresPlaceholders()` (`$1`, `$2`, ...) e isolamento estrito por `TenantID`.
3. **Compactação Automática de Janela de Contexto:**
   - `ContextCompactor` e `SummaryCompactor` (usando `ai.Provider` ou `SummaryFunc`) + `WithContextCompaction(maxTokens, keepRecent, compactor)`.
   - Quando `EstimateTokens(history...)` excede `maxTokens`, resume as mensagens antigas em uma mensagem consolidada e preserva as `keepRecent` mais recentes.
4. **Budget Guard por Execução e por Tenant:**
   - `MaxCostMicroCents` e `MaxTokens` em `AgentDefinition` e `RunRequest`, erro sentinela `ErrBudgetExceeded` e hook externo `WithBudgetChecker(fn)` (plugável em `modules/billing` e `modules/credits`), verificado antes do loop e a cada passo.
5. **Pré-processamento Multimodal na Entrada (`InputAttachment`):**
   - `RunRequest.Attachments` (`image`, `audio`, `pdf`, `file`) + `WithAttachmentProcessor(AttachmentProcessor)` para transcrever áudio, extrair texto de PDF ou encaminhar imagens como `ai.ImageURLPart` antes de chamar o modelo.
6. **Lifecycle Hooks (`RunHooks`):**
   - `WithRunHooks(RunHooks{BeforeModel, AfterModel, BeforeTool, AfterTool, OnError})` permite plugar `ai/guardrails`, `ai/traces`, `ai/approvals` e `ai/memory` sem acoplamento circular.

---

## Exemplos de Uso

### 1. Streaming em Tempo Real + Bridge para `runtime/events.Bus` (SSE)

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

	provider := ai.NewMockProvider("local").WithResponses(
		ai.ChatResponse{
			ID:      "resp_1",
			Model:   "fast-v1",
			Message: ai.AssistantMessage("Olá! Pedido #42 está a caminho."),
			Usage:   ai.Usage{InputTokens: 25, OutputTokens: 12, TotalTokens: 37, CostMicroCents: 120},
		},
	)

	runner := agents.NewRunner(
		provider,
		agents.WithEventBus(bus),
		agents.WithBudgetChecker(func(_ context.Context, req agents.BudgetCheckRequest) error {
			return nil
		}),
	)

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	_ = runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:                "support",
		Name:              "Assistente de Suporte",
		SystemPrompt:      "Responda de forma clara e objetiva em português.",
		Model:             "fast-v1",
		MaxCostMicroCents: 10_000,
		MaxTokens:         8_000,
		Active:            true,
	})

	stream, err := runner.RunStream(ctx, agents.RunRequest{
		AgentID:   "support",
		SessionID: "sess-01",
		Input:     "Qual o status do pedido 42?",
	})
	if err != nil {
		panic(err)
	}
	for ev := range stream {
		fmt.Printf("[%s] delta=%q\n", ev.Kind, ev.Delta)
	}
}
```

### 2. Persistência SQL, Compactação, Multimodal e Lifecycle Hooks

```go
store := agents.NewSQLSessionStore(db, agents.WithPostgresPlaceholders())
compactor := agents.NewSummaryCompactor(provider, "fast-v1")

runner := agents.NewRunner(
	provider,
	agents.WithSessionStore(store),
	agents.WithContextCompaction(4096, 6, compactor),
	agents.WithAttachmentProcessor(agents.DefaultAttachmentProcessor{}),
	agents.WithRunHooks(agents.RunHooks{
		BeforeTool: func(ctx context.Context, tc *ai.ToolCall) error {
			// Guardrail ou aprovacao humana antes de executar a ferramenta.
			return nil
		},
	}),
)
```

---

## Referência Completa da API

| Símbolo | Descrição |
| --- | --- |
| `NewRunner(provider, opts...) *Runner` | Cria o motor de agentes |
| `Run(ctx, req) (RunResult, error)` | Executa turno do agente com loop de ferramentas |
| `RunStream(ctx, req) (<-chan StreamEvent, error)` | Executa em streaming (`thinking`, `tool_call`, `tool_result`, `delta`, `handoff`, `done`, `error`) |
| `WithEventBus(bus *events.Bus)` | Publica eventos `agent.stream.*` no `runtime/events` |
| `Migrations() fs.FS` | Migrations SQL embutidas (`0001_create_agents_tables.sql`) |
| `NewSQLSessionStore(db, opts...)` | `SessionStore` sobre `*sql.DB` com `WithPostgresPlaceholders()` |
| `WithContextCompaction(maxTokens, keepRecent, compactor)` | Compactação automática de histórico |
| `SummaryCompactor` / `EstimateTokens` | Sumarizador de histórico e estimador de tokens |
| `WithBudgetChecker(fn)` / `ErrBudgetExceeded` | Controle de orçamento por execução e por tenant |
| `InputAttachment` / `WithAttachmentProcessor(p)` | Pré-processamento multimodal (áudio, PDF, imagem) |
| `RunHooks` / `WithRunHooks(hooks)` | Hooks `BeforeModel`, `AfterModel`, `BeforeTool`, `AfterTool`, `OnError` |
| `WithKnowledgeSearcher(fn)` / `WithPermissionChecker(fn)` / `WithUsageHook(fn)` | RAG, permissões *fail-closed* e auditoria |

---

## Migrations SQL

O módulo expõe `Migrations() fs.FS` contendo `0001_create_agents_tables.sql` com as tabelas:

- `agent_definitions` (`PRIMARY KEY (tenant_id, id)`)
- `agent_sessions` (`PRIMARY KEY (tenant_id, session_id)`)
- `agent_messages` (`PRIMARY KEY (tenant_id, session_id, seq)`)

Todas as tabelas possuem `tenant_id TEXT NOT NULL` e índices compostos para isolamento multi-tenant.

---

## Testes Offline

```bash
cd ai/agents && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Guia de Integração e Boas Práticas

O módulo `ai/agents` (`github.com/promovaweb/go-sdk/ai/agents`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Budget Guard ativo:** configure `MaxCostMicroCents` e `MaxTokens` por agente e integre `WithBudgetChecker` ao ledger de créditos do tenant.
- **Observabilidade:** combine `WithRunHooks`, `WithUsageHook` e `WithEventBus` para rastrear latência, uso de tokens e eventos em tempo real.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados

- **Tipos e interfaces:** `SessionStore`, `MemorySessionStore`, `SQLSessionStore`, `SQLStoreOption`, `ContextCompactor`, `SummaryCompactor`, `SummaryFunc`, `AttachmentKind`, `InputAttachment`, `AttachmentProcessor`, `AttachmentProcessorFunc`, `DefaultAttachmentProcessor`, `StreamEventKind`, `StreamEvent`, `BudgetCheckRequest`, `BudgetChecker`, `RunHooks`, `RunnerOption`, `Runner`, `AgentDefinition`, `ToolHandler`, `KnowledgeHit`, `KnowledgeResult`, `KnowledgeSearcher`, `PermissionChecker`, `RunUsageRecord`, `UsageHook`, `ToolTrace`, `RunRequest`, `RunResult`.
- **Opções `With*`:** `WithKnowledgeSearcher`, `WithPermissionChecker`, `WithUsageHook`, `WithSessionStore`, `WithClock`, `WithEventBus`, `WithContextCompaction`, `WithBudgetChecker`, `WithAttachmentProcessor`, `WithRunHooks`, `WithPostgresPlaceholders`, `WithSQLClock`.
- **Construtores e funções:** `NewMemorySessionStore`, `NewSQLSessionStore`, `NewSummaryCompactor`, `NewSummaryFuncCompactor`, `EstimateTokens`, `Migrations`, `NewRunner`.

### Compatibilidade com Outros Módulos do SDK

- Integra-se diretamente com `runtime/events` (`SSEHandler`) para streaming de agentes em tempo real.
- Integra-se com `modules/billing` e `modules/credits` via `WithBudgetChecker` e `WithUsageHook`.
- Integra-se com `ai/guardrails`, `ai/traces`, `ai/approvals` e `ai/memory` via `WithRunHooks` sem acoplamento circular.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
