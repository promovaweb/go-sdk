# `ai` — Contratos Unificados de IA, Roteamento e Contabilidade

Módulo base (`stdlib` pura, zero dependências externas) que define os contratos canônicos de IA do SDK: `Provider`, `StreamProvider`, `Embedder`, mensagens multimodais, `ToolDefinition`/`ToolCall`, `Usage` em inteiros (`int64`, sem `float64`), `StructuredOutput[T]`, `Router` com fallback ordenado e `UsageHook`, redação de segredos (`Secret`, `RedactSecrets`) e `MockProvider` para testes offline.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai
```

## Quando usar e integrações

- **Quando usar**: sempre que sua aplicação integrar um ou mais provedores de LLM mantendo domínio desacoplado, contabilidade exata de tokens/custos e testes determinísticos offline.
- **Integrações recomendadas**:
  - `ai/openai`, `ai/openrouter`, `ai/opencode` como implementações concretas de `Provider`.
  - `ai/agents` para orquestração de ferramentas, MCP e RAG sobre qualquer `Provider`.
  - `ai/media` para imagem, visão, transcrição e síntese de voz reutilizando `ai.Usage` e `ai.Secret`.
  - `modules/credits` conectado ao `UsageHook` do `Router` para debitar consumo por tenant.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/ai"
)

type Summary struct {
	Title string `json:"title"`
	Score int    `json:"score"`
}

func main() {
	mock := ai.NewMockProvider("primary").WithResponses(ai.ChatResponse{
		Message: ai.AssistantMessage(`{"title":"Go SDK","score":10}`),
		Model:   "gpt-4o-mini",
		Usage:   ai.Usage{InputTokens: 20, OutputTokens: 12, TotalTokens: 32, CostMicroCents: 150},
	})

	router := ai.NewRouter(mock).
		WithDefaultRoutes(
			ai.Route{Provider: "primary", Model: "gpt-4o-mini"},
			ai.Route{Provider: "backup", Model: "anthropic/claude-3.5-sonnet"},
		).
		WithUsageHook(func(_ context.Context, usage ai.Usage, resp ai.ChatResponse) {
			log.Printf("provider=%s model=%s total_tokens=%d micro_cents=%d",
				resp.Provider, resp.Model, usage.TotalTokens, usage.CostMicroCents)
		})

	req := ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Responda apenas em JSON válido."),
			ai.UserMessage("Resuma o módulo ai."),
		},
	}

	out, err := ai.StructuredOutput[Summary](context.Background(), router, req)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("title=%s score=%d\n", out.Title, out.Score)
}
```

## Referência da API

### Interfaces principais

- `Provider`: `Name() string`, `Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)`.
- `StreamProvider`: `Stream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)`.
- `Embedder`: `Embed(ctx context.Context, req EmbedRequest) (EmbedResponse, error)`.

### Mensagens, partes e ferramentas

- `Role`: `RoleSystem`, `RoleUser`, `RoleAssistant`, `RoleTool`.
- `PartType`: `PartText`, `PartImageURL`, `PartAudio`.
- Construtores: `TextPart(text)`, `ImageURLPart(url)`, `AudioPart(mimeType, data)`.
- `Message`: `SystemMessage(text)`, `UserMessage(text)`, `AssistantMessage(text)`, `ToolMessage(id, text)`, `Text()`, `Clone()`.
- `ToolDefinition`, `ToolCall` (com `Clone()` defensivo contra mutação concorrente).

### Contabilidade e segurança

- `Usage`: `InputTokens`, `OutputTokens`, `TotalTokens`, `CostMicroCents` (todos `int64`), com `Add(Usage)`.
- `Secret`: redigido automaticamente em `fmt`, `slog`, JSON e texto.
- `ProviderError`: erro estruturado com redação automática via `RedactSecrets`.
- Erros sentinela: `ErrProviderNotFound`, `ErrNoRoutes`, `ErrAllRoutesFailed`, `ErrInvalidJSON`, `ErrNilProvider`.

### Structured Output, Router e Mock

- `StructuredOutput[T](ctx, provider, req) (T, error)` — aceita JSON puro ou bloco markdown ` ```json `; retorna `ErrInvalidJSON` em falha.
- `Route`: `{Provider, Model}`.
- `UsageHook`: `func(ctx context.Context, usage Usage, resp ChatResponse)`.
- `NewRouter(providers ...Provider) *Router`:
  - `Name()`, `Register(p)`, `Provider(name)`
  - `WithUsageHook(fn UsageHook) *Router`
  - `WithDefaultRoutes(routes ...Route) *Router`
  - `Chat(ctx, req)` e `ChatWithFallback(ctx, req, routes)` (respeita cancelamento de `ctx` e agrega erros com `errors.Join` em `ErrAllRoutesFailed`).
- `NewMockProvider(name string)` — implementa `Provider`, `StreamProvider` e `Embedder` em memória (`WithResponses`, `WithErrors`, `WithChatFunc`, `Calls`, `Reset`).

## Verificação

```bash
cd ai && GOWORK=off go vet ./... && GOWORK=off go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/ai/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/ai.md
