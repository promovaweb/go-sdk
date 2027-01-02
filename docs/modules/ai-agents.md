# Módulo `ai/agents`

O módulo `github.com/promovaweb/go-sdk/ai/agents` implementa o motor de agentes de IA do `go-sdk` com suporte a prompts de sistema, ferramentas customizadas, servidores MCP em memória (`runtime/mcp`), busca em bases de conhecimento (RAG com citações), permissões fail-closed, auditoria de consumo e memória de sessão multi-tenant.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/agents
```

- **Import path:** `github.com/promovaweb/go-sdk/ai/agents`
- **Go:** `1.27+`
- **Dependências diretas:** `ai`, `core/identity`, `core/tenant` e `runtime/mcp` (sem dependências externas diretas).

---

## Contratos Principais

- **`AgentDefinition`**: define `ID`, `TenantID`, `Name`, `Description`, `SystemPrompt`, `Model`, `ProviderName`, `Temperature`, `MaxSteps` (padrão `8`), `KnowledgeBaseIDs`, `AllowedTools`, `FallbackToHuman`, `Metadata` e `Active`.
- **`Runner`**: criado via `NewRunner(provider, opts...)`, gerencia agentes por tenant (`RegisterAgent`, `GetAgent`, `ListAgents`), ferramentas customizadas (`RegisterTool`), servidores MCP (`RegisterMCPServer`) e execução multi-turno (`Run`).
- **`SessionStore` / `MemorySessionStore`**: armazena histórico por `TenantID` + `SessionID` com limite configurável de mensagens e acesso thread-safe.
- **Opções do Runner**: `WithKnowledgeSearcher`, `WithPermissionChecker`, `WithUsageHook`, `WithSessionStore` e `WithClock`.

---

## Integração com `runtime/mcp`

`RegisterMCPServer(name string, srv *sdkmcp.Server)` descobre as ferramentas via `srv.Catalog()` e executa chamadas em memória via `srv.CallTool(ctx, toolName, argsMap)`, preservando o pipeline completo de autenticação, tenant, permissões e auditoria do servidor MCP.

---

## Segurança Fail-Closed e Limites

- **Multi-tenant**: todas as operações de agente exigem `tenant.Require(ctx)` e isolam dados por tenant.
- **Allowlist e Permissões**: quando `AllowedTools` está vazio, ferramentas MCP de escrita/exclusão não são expostas; quando preenchido, apenas as ferramentas listadas podem ser chamadas. O `PermissionChecker` valida cada invocação contra `identity.Actor`.
- **Guarda de Iterações**: `Run` interrompe o loop ao atingir `MaxSteps` e retorna `ErrMaxStepsExceeded`.

---

## Testes Offline

```bash
cd ai/agents && go vet ./... && go test -race -v ./...
```
