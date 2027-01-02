# `ai/agents` — Runtime de Agentes de IA com MCP, RAG e Permissões

## Visão Geral e Casos de Uso

O pacote `ai/agents` orquestra agentes de IA sobre qualquer `ai.Provider`, integrando ferramentas customizadas, servidores MCP em memória (`runtime/mcp`), busca em bases de conhecimento (`KnowledgeSearcher` / RAG), verificação de permissões *fail-closed* (`PermissionChecker`), histórico por sessão (`SessionStore`) e hook de consumo (`UsageHook`).

- **Termfy Go**: executa agentes locais com ferramentas registradas e limite de passos (`MaxSteps`).
- **Full-Stack Go**: isola definições de agentes por tenant (`tenant.Require`) e contabiliza uso por execução.
- **Laravel Go**: mantém memória de sessão plugável (`MemorySessionStore` ou banco) e auditoria completa de chamadas de ferramentas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/agents
```

Dependências internas:

- `github.com/promovaweb/go-sdk/ai`
- `github.com/promovaweb/go-sdk/core/identity`
- `github.com/promovaweb/go-sdk/core/tenant`
- `github.com/promovaweb/go-sdk/runtime/mcp`

## Arquitetura e Segurança

- **Multi-tenancy *fail-closed***: `RegisterAgent`, `GetAgent` e `ListAgents` exigem `tenant.Require(ctx)` e impedem registrar um agente cujo `TenantID` divirja do contexto.
- **Permissões antes de executar**: `WithPermissionChecker` permite bloquear ferramentas sensíveis antes de qualquer execução.
- **Limite de passos**: `MaxSteps` assume `DefaultMaxSteps` quando não informado, evitando loops infinitos de tool calling.
- **RAG automático**: quando `WithKnowledgeSearcher` está configurado e `AgentDefinition.KnowledgeBaseIDs` não é vazio, a ferramenta `search_knowledge` é exposta automaticamente ao modelo.

## Exemplos Completos de Código em Go

### Exemplo 1: Registrar agente isolado por tenant com `ai.MockProvider`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	mock := ai.NewMockProvider("mock")
	runner := agents.NewRunner(
		mock,
		agents.WithSessionStore(agents.NewMemorySessionStore(agents.DefaultMaxSessionMessages)),
	)

	ctx := tenant.WithContext(context.Background(), "acme")
	err := runner.RegisterAgent(ctx, agents.AgentDefinition{
		ID:           "support-bot",
		SystemPrompt: "Você ajuda clientes da ACME.",
		MaxSteps:     5,
	})
	if err != nil {
		panic(err)
	}

	list, err := runner.ListAgents(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("agentes registrados:", len(list))
}
```

## Referência Completa da API

### Opções de `Runner`

- `WithKnowledgeSearcher(fn KnowledgeSearcher)`
- `WithPermissionChecker(fn PermissionChecker)`
- `WithUsageHook(fn UsageHook)`
- `WithSessionStore(store SessionStore)`
- `WithClock(clock func() time.Time)`

### Métodos principais de `Runner`

- `NewRunner(provider ai.Provider, opts ...RunnerOption) *Runner`
- `RegisterAgent(ctx context.Context, def AgentDefinition) error`
- `GetAgent(ctx context.Context, id string) (AgentDefinition, error)`
- `ListAgents(ctx context.Context) ([]AgentDefinition, error)`

### Memória

- `NewMemorySessionStore(maxMessages int)` — armazenamento thread-safe em memória com limite `DefaultMaxSessionMessages`.

## Testes Offline

```bash
cd ai && go test -race ./agents/...
```

- Combine `ai.NewMockProvider`, `agents.NewMemorySessionStore` e `agents.WithClock` para testes 100% determinísticos e offline.
