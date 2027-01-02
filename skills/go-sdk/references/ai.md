# Usar `ai`

O módulo `github.com/promovaweb/go-sdk/ai` fornece os contratos base da camada de IA (`Provider`, `StreamProvider`, `Embedder`), decodificação tipada (`StructuredOutput[T]`), `Router` com fallback e `UsageHook`, proteção de credenciais (`Secret` e `ProviderError`) e `MockProvider` para testes offline (`go 1.27`, biblioteca padrão pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai
```

## Contratos e Tipos

- Interfaces: `Provider` (`Name`, `Chat`), `StreamProvider` (`Stream`), `Embedder` (`Embed`).
- Mensagens: `Role` (`RoleSystem`, `RoleUser`, `RoleAssistant`, `RoleTool`), `Part` (`PartText`, `PartImageURL`, `PartAudio`), `Message`, `ToolDefinition`, `ToolCall`.
- Requisições e respostas: `ChatRequest`, `ChatResponse`, `StreamChunk`, `EmbedRequest`, `EmbedResponse`.
- Contabilidade inteira: `Usage` (`InputTokens`, `OutputTokens`, `TotalTokens`, `CostMicroCents int64`, sem `float64`) com `Add(Usage)`.
- Segurança: `Secret` (redigido em `fmt`, `slog`, JSON e texto) e `ProviderError` (redação automática de chaves via `RedactSecrets`).
- Erros sentinela: `ErrProviderNotFound`, `ErrNoRoutes`, `ErrAllRoutesFailed`, `ErrInvalidJSON`, `ErrNilProvider`.

## Structured Output, Router e Mock

- `StructuredOutput[T](ctx, provider, req)`: extrai JSON puro ou em bloco markdown ` ```json ` e decodifica em `T`, retornando `ErrInvalidJSON` em falha.
- `NewRouter(providers...)`: roteia via `ChatWithFallback(ctx, req, routes)` em ordem de fallback e notifica `WithUsageHook(func(ctx, Usage, ChatResponse))` em cada sucesso (pronto para integrar com `modules/credits`).
- `NewMockProvider(name)`: implementa `Provider`, `StreamProvider` e `Embedder` em memória, thread-safe, com `WithResponses`, `WithErrors`, `WithChatFunc`, `Calls` e `Reset`.

## Verificação

```bash
cd ai && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
