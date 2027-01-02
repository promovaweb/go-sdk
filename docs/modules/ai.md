# `ai` — Contratos Unificados de IA, Roteamento com Fallback e Contabilidade

## Visão Geral e Casos de Uso

O pacote `ai` define os contratos canônicos do **Promovaweb Go SDK** para provedores de LLM: mensagens multimodais (`PartText`, `PartImageURL`, `PartAudio`), definições e chamadas de ferramentas (`ToolDefinition`, `ToolCall`), `Usage` em microcentavos inteiros (sem `float64`), `StructuredOutput`, `Router` com fallback ordenado, `UsageHook` e `MockProvider` para testes offline. É **stdlib pura**.

- **Termfy Go**: alterna entre provedores (OpenAI, OpenRouter, OpenCode) sem reescrever fluxos de CLI ou agentes.
- **Full-Stack Go**: centraliza `UsageHook` para debitar créditos por tenant em cada chamada bem-sucedida.
- **Laravel Go**: padroniza contratos de chat, streaming, embeddings e testes unitários determinísticos com `MockProvider`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Contabilidade sem ponto flutuante**: `Usage` armazena tokens e custo em inteiros (`int64`), evitando erros de arredondamento financeiro.
- **Cópias defensivas**: `Part.Clone()`, `ToolDefinition.Clone()`, `ToolCall.Clone()` e `Message.Clone()` evitam mutação concorrente de slices.
- **Redação de segredos**: o tipo `ai.Secret` e o helper `ai.RedactSecrets` mascaram chaves de API em logs e erros.
- **Fallback controlado**: `Router.ChatWithFallback` respeita cancelamento de `context.Context` imediatamente e agrega erros de todas as rotas via `errors.Join` quando todas falham (`ErrAllRoutesFailed`).

## Exemplos Completos de Código em Go

### Exemplo 1: `Router` com fallback ordenado e `UsageHook`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
)

func main() {
	mock := ai.NewMockProvider("primary")
	router := ai.NewRouter(mock).
		WithDefaultRoutes(
			ai.Route{Provider: "primary", Model: "gpt-4o-mini"},
			ai.Route{Provider: "backup", Model: "anthropic/claude-3.5-sonnet"},
		).
		WithUsageHook(func(_ context.Context, usage ai.Usage, resp ai.ChatResponse) {
			fmt.Printf("usage provider=%s model=%s in=%d\n", resp.Provider, resp.Model, usage.InputTokens)
		})

	_, err := router.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Seja direto."),
			ai.UserMessage("Resuma em uma frase o que é Go."),
		},
	})
	fmt.Println("erro:", err)
}
```

### Exemplo 2: Mensagens multimodais e `ToolDefinition`

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/ai"
)

func main() {
	msg := ai.Message{
		Role: ai.RoleUser,
		Parts: []ai.Part{
			ai.TextPart("Descreva a imagem."),
			ai.ImageURLPart("https://example.com/chart.png"),
		},
	}
	fmt.Println("texto consolidado:", msg.Text())
}
```

## Referência Completa da API

### Erros sentinela

- `ErrProviderNotFound`, `ErrNoRoutes`, `ErrAllRoutesFailed`, `ErrInvalidJSON`, `ErrNilProvider`.

### Tipos e construtores principais

- `Role`: `RoleSystem`, `RoleUser`, `RoleAssistant`, `RoleTool`.
- `PartType`: `PartText`, `PartImageURL`, `PartAudio`.
- `Part`: `TextPart(text)`, `ImageURLPart(url)`, `AudioPart(mimeType, data)`, `Clone()`.
- `ToolDefinition`, `ToolCall`, `Message` (`SystemMessage`, `UserMessage`, `AssistantMessage`, `ToolMessage`, `Text()`, `Clone()`).
- `Usage`: `{InputTokens int64, ...}`.
- `Route`: `{Provider, Model}`.
- `UsageHook`: `func(ctx context.Context, usage Usage, resp ChatResponse)`.
- `Router`: `NewRouter(providers...)`, `Name()`, `Register(p)`, `Provider(name)`, `WithUsageHook(fn)`, `WithDefaultRoutes(routes...)`, `Chat(ctx, req)`, `ChatWithFallback(ctx, req, routes)`.
- `MockProvider`: `NewMockProvider(name)`.

## Testes Offline

```bash
cd ai && go test -race ./...
```

- Use `ai.NewMockProvider("nome")` para testar fallback, cancelamento de contexto, `UsageHook` e `StructuredOutput` 100% offline.
