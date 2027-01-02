# Referência: `ai/provider/anthropic`

Módulo: `github.com/promovaweb/go-sdk/ai/provider/anthropic` (pacote `anthropic`).

## Interfaces implementadas

- `ai.Provider` (`Name() string`, `Chat(ctx, ai.ChatRequest) (ai.ChatResponse, error)`)
- `ai.StreamProvider` (`Stream(ctx, ai.ChatRequest) (<-chan ai.StreamChunk, error)`)

## Construtor e Opções

```go
p, err := anthropic.New(
	anthropic.Config{
		APIKey:       os.Getenv("ANTHROPIC_API_KEY"),
		BaseURL:      "", // padrão: https://api.anthropic.com
		Version:      "", // padrão: 2023-06-01
		DefaultModel: "claude-sonnet-4-20250514",
		MaxRetries:   2,
	},
	anthropic.WithPromptCaching(true),
	anthropic.WithThinkingBudget(2048),
	anthropic.WithHTTPClient(hc),
)
```

## Pontos de Atenção

- Endpoint: `POST /v1/messages` com headers `x-api-key` e `anthropic-version`.
- `ai.Usage` soma `input_tokens + cache_creation_input_tokens + cache_read_input_tokens` em `InputTokens` (`int64`).
- Retry automático em `429`/`5xx`/`529` respeitando `Retry-After` com sleep cancelável via `ctx`.
- Todos os erros retornam `*ai.ProviderError` com `APIKey` redigida.
