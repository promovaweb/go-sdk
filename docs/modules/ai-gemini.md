# `ai/provider/gemini` — Provedor Google Gemini

## Visão Geral e Casos de Uso

O módulo `ai/provider/gemini` implementa `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` diretamente sobre a Google Gemini API (`/v1beta/models/{model}:generateContent`, `:streamGenerateContent?alt=sse` e `:embedContent`), usando apenas a biblioteca padrão do Go.

- **Multimodal nativo:** texto, imagem (`URL` ou `data:` URI) e áudio (`inlineData` base64).
- **Structured Output:** aplica `responseMimeType = "application/json"` e `responseSchema` quando `req.JSONSchema` é informado.
- **Context Caching:** associa `cachedContent` via `WithCachedContent(name)`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/provider/gemini
```

Dependência interna: `github.com/promovaweb/go-sdk/ai`.

## Arquitetura e Segurança

- Envia `x-goog-api-key` no header e redige `APIKey` e `?key=...` em qualquer erro de transporte ou API.
- Retry automático com backoff exponencial respeitando `Retry-After` em HTTP `429` e `5xx`.

## Exemplo Completo

```go
provider, err := gemini.New(
	gemini.Config{
		APIKey:       os.Getenv("GEMINI_API_KEY"),
		DefaultModel: "gemini-2.5-flash",
	},
	gemini.WithCachedContent("cachedContents/ctx-1"),
)
if err != nil {
	return err
}

resp, err := provider.Chat(ctx, ai.ChatRequest{
	Messages: []ai.Message{ai.UserMessage("Resuma o documento.")},
})
```

## Referência da API

- `ProviderName = "gemini"`, `DefaultBaseURL = "https://generativelanguage.googleapis.com"`.
- `Config`: `{APIKey, BaseURL, DefaultModel, MaxRetries}`.
- `Option`: `WithHTTPClient`, `WithCachedContent`, `WithMaxRetries`, `WithBaseDelay`.
- `New(cfg, opts...) (*Provider, error)`.
- `(*Provider) Name()`, `Chat(ctx, req)`, `Stream(ctx, req)`, `Embed(ctx, req)`.
