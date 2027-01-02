# `ai/provider/ollama` — Provedor Ollama (Local e VPS)

## Visão Geral e Casos de Uso

O módulo `ai/provider/ollama` implementa `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` diretamente sobre a API HTTP do Ollama (`/api/chat` e `/api/embed`), usando apenas a biblioteca padrão do Go.

- **Self-hosted:** `BaseURL` padrão `http://localhost:11434`, configurável para VPS dedicada.
- **`APIKey` opcional:** envia `Authorization: Bearer ...` quando configurada para proxies autenticados, sempre com redação automática em erros.
- **Streaming NDJSON e Tool Calling:** leitura incremental por linha JSON e suporte completo a ferramentas e `JSONSchema`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/provider/ollama
```

Dependência interna: `github.com/promovaweb/go-sdk/ai`.

## Exemplo Completo

```go
provider, err := ollama.New(ollama.Config{
	BaseURL:      os.Getenv("OLLAMA_BASE_URL"),
	APIKey:       os.Getenv("OLLAMA_API_KEY"),
	DefaultModel: "llama3.2",
})
if err != nil {
	return err
}

resp, err := provider.Chat(ctx, ai.ChatRequest{
	Messages: []ai.Message{ai.UserMessage("Olá!")},
})
```

## Referência da API

- `ProviderName = "ollama"`, `DefaultBaseURL = "http://localhost:11434"`.
- `Config`: `{BaseURL, APIKey, DefaultModel, MaxRetries}`.
- `Option`: `WithHTTPClient`, `WithMaxRetries`, `WithBaseDelay`.
- `New(cfg, opts...) (*Provider, error)`.
- `(*Provider) Name()`, `Chat(ctx, req)`, `Stream(ctx, req)`, `Embed(ctx, req)`.
