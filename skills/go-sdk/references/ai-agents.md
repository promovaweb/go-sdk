# `ai/agents` — Runtime de Agentes de IA com MCP, RAG e Permissões

Motor de orquestração de agentes de IA sobre qualquer `ai.Provider`, com suporte a ferramentas customizadas, servidores MCP em memória (`runtime/mcp`), busca em bases de conhecimento (`search_knowledge`), handoff para atendimento humano (`handoff_to_human`), verificação de permissões *fail-closed*, auditoria de consumo e memória de sessão isolada por tenant.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/agents
```

Dependências internas: `ai`, `core/identity`, `core/tenant`, `runtime/mcp`.

## Quando usar e integrações

- **Quando usar**: construir assistentes e agentes autônomos com loop `Chat -> ToolCalls -> resposta final`, limite de passos (`MaxSteps`), histórico de sessão e controle de acesso por ator/tenant.
- **Integrações recomendadas**:
  - `ai` para provedores (`Router` com fallback) e `MockProvider` em testes.
  - `ai/filesearch/gemini` como backend do `KnowledgeSearcher` para RAG com citações.
  - `core/tenant` e `core/identity` para isolamento multi-tenant e auditoria de ator.
  - `runtime/mcp` para registrar servidores MCP em memória via `RegisterMCPServer`.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	mock := ai.NewMockProvider("mock")
	store := agents.NewMemorySessionStore(agents.DefaultMaxSessionMessages)

	runner := agents.NewRunner(
		mock,
		agents.WithSessionStore(store),
		agents.WithPermissionChecker(func(_ context.Context, actor identity.Actor, tool string) error {
			if tool == "delete_record" && !actor.HasRole("admin") {
				return agents.ErrPermissionDenied
			}
			return nil
		}),
		agents.WithUsageHook(func(_ context.Context, rec agents.RunUsageRecord) {
			log.Printf("tenant=%s agent=%s steps=%d tokens=%d",
				rec.TenantID, rec.AgentID, rec.Steps, rec.Usage.TotalTokens)
		}),
	)

	runner.RegisterTool(ai.ToolDefinition{
		Name:        "get_status",
		Description: "Consulta o status de um pedido",
	}, func(_ context.Context, raw json.RawMessage) (any, error) {
		return map[string]string{"status": "em_transito"}, nil
	})

	ctx := tenant.WithContext(context.Background(), "acme")
	err := runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "support-bot",
		Name:         "Suporte ACME",
		SystemPrompt: "Você ajuda clientes da ACME com objetividade.",
		MaxSteps:     5,
		AllowedTools: []string{"get_status"},
		Active:       true,
	})
	if err != nil {
		log.Fatal(err)
	}

	list, err := runner.ListAgents(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("agentes registrados: %d\n", len(list))
}
```

## Referência da API

### Constantes e erros sentinela

- `DefaultMaxSteps = 8` — limite padrão de iterações no loop de ferramentas.
- `DefaultMaxSessionMessages = 50` — limite padrão de mensagens por sessão.
- `SearchKnowledgeToolName = "search_knowledge"` — ferramenta automática quando `KnowledgeBaseIDs` não está vazio e `WithKnowledgeSearcher` está configurado.
- `HandoffToolName = "handoff_to_human"` — ferramenta automática quando `FallbackToHuman` está ativo.
- Erros: `ErrNilProvider`, `ErrAgentNotFound`, `ErrAgentInactive`, `ErrInvalidAgent`, `ErrInvalidTool`, `ErrNilMCPServer`, `ErrToolNotFound`, `ErrToolNotAllowed`, `ErrPermissionDenied`, `ErrMaxStepsExceeded`.

### Tipos principais

- `AgentDefinition`: `ID`, `TenantID`, `Name`, `Description`, `SystemPrompt`, `Model`, `ProviderName`, `Temperature`, `MaxSteps`, `KnowledgeBaseIDs`, `AllowedTools`, `FallbackToHuman`, `Metadata`, `Active` (possui `Clone()`).
- `ToolHandler`: `func(ctx context.Context, args json.RawMessage) (any, error)`.
- `KnowledgeSearcher`: `func(ctx context.Context, baseIDs []string, question string) (KnowledgeResult, error)`.
- `KnowledgeResult`: `Answer`, `Citations []KnowledgeHit`, `TokensUsed int64`.
- `PermissionChecker`: `func(ctx context.Context, actor identity.Actor, toolName string) error`.
- `RunUsageRecord`: `TenantID`, `AgentID`, `SessionID`, `ActorID`, `Model`, `Provider`, `Steps`, `Usage ai.Usage`, `Duration`, `Timestamp`, `Err`.
- `UsageHook`: `func(ctx context.Context, rec RunUsageRecord)`.

### Runner e opções `With*`

- `NewRunner(provider ai.Provider, opts ...RunnerOption) *Runner`
- `WithKnowledgeSearcher(fn KnowledgeSearcher)`
- `WithPermissionChecker(fn PermissionChecker)`
- `WithUsageHook(fn UsageHook)`
- `WithSessionStore(store SessionStore)`
- `WithClock(clock func() time.Time)`
- Métodos: `RegisterAgent(ctx, def)`, `GetAgent(ctx, id)`, `ListAgents(ctx)`, `RegisterTool(def, fn)`, `RegisterMCPServer(name, srv)`, `Run(ctx, req)`.
- Memória: `NewMemorySessionStore(maxMessages int)` — thread-safe e isolado por `(TenantID, SessionID)`.

### Segurança multi-tenant

- `RegisterAgent`, `GetAgent`, `ListAgents` e `Run` exigem `tenant.Require(ctx)` (*fail-closed*).
- Registrar agente cujo `TenantID` difere do contexto retorna `ErrInvalidAgent`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/ai/agents/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/ai-agents.md
