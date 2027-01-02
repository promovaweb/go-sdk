# Referência: `ai/provider/ollama`

Módulo: `github.com/promovaweb/go-sdk/ai/provider/ollama` (pacote `ollama`).

## Interfaces implementadas

- `ai.Provider` (`Name()`, `Chat(ctx, ai.ChatRequest)`)
- `ai.StreamProvider` (`Stream(ctx, ai.ChatRequest)`)
- `ai.Embedder` (`Embed(ctx, ai.EmbedRequest)`)

## Construtor e Opções

```go
p, err := ollama.New(
	ollama.Config{
		BaseURL:      "", // padrão: http://localhost:11434
		APIKey:       "", // opcional (proxy/VPS)
		DefaultModel: "llama3.2",
		MaxRetries:   2,
	},
	ollama.WithHTTPClient(hc),
)
```

## Pontos de Atenção

- Endpoints: `POST /api/chat` (NDJSON em streaming) e `POST /api/embed`.
- Suporta tool calling e `JSONSchema` (`format`).
- Quando `APIKey` é configurada, envia `Authorization: Bearer ...` e redige o token em `*ai.ProviderError`.
- Retry automático em `429`/`5xx` respeitando `Retry-After` com sleep cancelável via `ctx`.
