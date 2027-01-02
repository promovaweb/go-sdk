# Usar `ai/agents`

O módulo `github.com/promovaweb/go-sdk/ai/agents` fornece o motor de agentes de IA do `go-sdk` com ferramentas customizadas, servidores MCP em memória (`runtime/mcp` via `Catalog()` e `CallTool()`), RAG com citações (`search_knowledge`), permissões fail-closed, auditoria de consumo e memória de sessão isolada por tenant (`go 1.27`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/agents
```

## Contratos e Opções

- `AgentDefinition`: `ID`, `TenantID`, `Name`, `Description`, `SystemPrompt`, `Model`, `ProviderName`, `Temperature`, `MaxSteps` (padrão `8`), `KnowledgeBaseIDs`, `AllowedTools`, `FallbackToHuman`, `Metadata`, `Active`.
- `NewRunner(provider, opts...)`: opções `WithKnowledgeSearcher`, `WithPermissionChecker`, `WithUsageHook`, `WithSessionStore`, `WithClock`.
- Registro: `RegisterAgent(ctx, def)`, `GetAgent(ctx, id)`, `ListAgents(ctx)`, `RegisterTool(def, fn)`, `RegisterMCPServer(name, srv)`.
- Execução: `Run(ctx, RunRequest) (RunResult, error)` exige `tenant.Require(ctx)` (fail-closed), executa o loop `Chat -> ToolCalls -> resposta final`, acumula `TotalUsage`, `Citations` e `ToolTrace`, persiste histórico na sessão e dispara `UsageHook`.
- Memória: `SessionStore` e `NewMemorySessionStore(maxMessages)` thread-safe isolados por `TenantID`/`SessionID`.
- Erros sentinela: `ErrNilProvider`, `ErrAgentNotFound`, `ErrAgentInactive`, `ErrInvalidAgent`, `ErrInvalidTool`, `ErrNilMCPServer`, `ErrToolNotFound`, `ErrToolNotAllowed`, `ErrPermissionDenied`, `ErrMaxStepsExceeded`.

## Verificação

```bash
cd ai/agents && go vet ./... && go test -race -v ./...
```
