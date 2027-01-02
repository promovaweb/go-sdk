# Referência: `ai/provider/gemini`

Módulo: `github.com/promovaweb/go-sdk/ai/provider/gemini` (pacote `gemini`).

## Interfaces implementadas

- `ai.Provider` (`Name()`, `Chat(ctx, ai.ChatRequest)`)
- `ai.StreamProvider` (`Stream(ctx, ai.ChatRequest)`)
- `ai.Embedder` (`Embed(ctx, ai.EmbedRequest)`)

## Construtor e Opções

```go
p, err := gemini.New(
	gemini.Config{
		APIKey:       os.Getenv("GEMINI_API_KEY"),
		BaseURL:      "", // padrão: https://generativelanguage.googleapis.com
		DefaultModel: "gemini-2.5-flash",
		MaxRetries:   2,
	},
	gemini.WithCachedContent("cachedContents/meu-cache"),
	gemini.WithHTTPClient(hc),
)
```

## Pontos de Atenção

- Endpoints: `:generateContent`, `:streamGenerateContent?alt=sse`, `:embedContent`.
- Suporte nativo a texto, imagem (`URL` ou `data:` URI), áudio (`inlineData` base64) e `JSONSchema`.
- Envia `x-goog-api-key` e redige `APIKey` e `?key=...` em `*ai.ProviderError`.
- Retry automático em `429`/`5xx` respeitando `Retry-After` com sleep cancelável via `ctx`.
