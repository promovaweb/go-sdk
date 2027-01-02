# `ai/agents` — Runtime de Agentes de IA v2 (Streaming, SQL, Compactação, Budget e Multimídia)

Motor de orquestração de agentes de IA sobre qualquer `ai.Provider`, com streaming em tempo real (`RunStream` + `runtime/events`), persistência SQL (`SQLSessionStore` + `Migrations() fs.FS`), compactação automática de contexto (`ContextCompactor`), Budget Guard (`MaxCostMicroCents`, `MaxTokens`, `BudgetChecker`), pré-processamento multimodal (`InputAttachment` + `AttachmentProcessor`) e Lifecycle Hooks (`RunHooks`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/agents
```

Dependências internas: `ai`, `core/identity`, `core/tenant`, `runtime/events`, `runtime/mcp`.

## Quando usar e integrações

- **Quando usar**: construir assistentes e agentes autônomos de produção com loop `Chat/Stream -> ToolCalls -> resposta final`, SSE em tempo real, persistência SQL multi-tenant, compactação de histórico, controle de custos e anexos multimodais.
- **Integrações recomendadas**:
  - `runtime/events` via `WithEventBus(bus)` para entrega SSE/WebSocket em `agent.stream.*`.
  - `modules/billing` / `modules/credits` via `WithBudgetChecker` e `WithUsageHook`.
  - `ai/guardrails`, `ai/traces`, `ai/approvals` e `ai/memory` via `WithRunHooks`.
  - `runtime/mcp` via `RegisterMCPServer`.

## Referência da API

### Constantes e erros sentinela

- `DefaultMaxSteps = 8`, `DefaultMaxSessionMessages = 50`, `SearchKnowledgeToolName = "search_knowledge"`, `HandoffToolName = "handoff_to_human"`.
- `StreamEventKind`: `StreamThinking`, `StreamToolCall`, `StreamToolResult`, `StreamDelta`, `StreamHandoff`, `StreamDone`, `StreamError`.
- `AttachmentKind`: `AttachmentImage`, `AttachmentAudio`, `AttachmentPDF`, `AttachmentFile`.
- Erros: `ErrNilProvider`, `ErrAgentNotFound`, `ErrAgentInactive`, `ErrInvalidAgent`, `ErrInvalidTool`, `ErrNilMCPServer`, `ErrToolNotFound`, `ErrToolNotAllowed`, `ErrPermissionDenied`, `ErrMaxStepsExceeded`, `ErrBudgetExceeded`.

### Runner e opções `With*`

- `NewRunner(provider ai.Provider, opts ...RunnerOption) *Runner`
- `WithKnowledgeSearcher`, `WithPermissionChecker`, `WithUsageHook`, `WithSessionStore`, `WithClock`
- `WithEventBus(bus *events.Bus)`
- `WithContextCompaction(maxTokens int64, keepRecent int, compactor ContextCompactor)`
- `WithBudgetChecker(fn BudgetChecker)`
- `WithAttachmentProcessor(p AttachmentProcessor)`
- `WithRunHooks(hooks RunHooks)`
- Métodos: `RegisterAgent`, `GetAgent`, `ListAgents`, `RegisterTool`, `RegisterMCPServer`, `Run`, `RunStream`.

### Persistência, Compactação e Multimodal

- `Migrations() fs.FS` (`0001_create_agents_tables.sql`: `agent_definitions`, `agent_sessions`, `agent_messages`).
- `NewSQLSessionStore(db *sql.DB, opts ...SQLStoreOption)` (`WithPostgresPlaceholders()`, `WithSQLClock(...)`).
- `NewSummaryCompactor(provider, model)` / `NewSummaryFuncCompactor(fn)` / `EstimateTokens(msgs...)`.
- `DefaultAttachmentProcessor` / `AttachmentProcessorFunc`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/ai/agents/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/ai-agents.md
