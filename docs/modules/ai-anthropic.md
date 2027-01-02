# `ai/provider/anthropic` — Provedor Anthropic (Claude)

## Visão Geral e Casos de Uso

O módulo `ai/provider/anthropic` implementa `ai.Provider` e `ai.StreamProvider` diretamente sobre a Anthropic Messages API (`POST /v1/messages`), usando apenas a biblioteca padrão do Go.

- **Prompt Caching:** reduz latência e custo de contexto repetido via `WithPromptCaching(true)` (`cache_control: {"type": "ephemeral"}`).
- **Extended Thinking:** habilita raciocínio estendido configurável via `WithThinkingBudget(n)`.
- **Fallback automático:** pluga `*anthropic.Provider` diretamente em `ai.NewRouter(...)`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/provider/anthropic
```

Dependência interna: `github.com/promovaweb/go-sdk/ai`.

## Arquitetura e Segurança

- Envia `x-api-key` e `anthropic-version` (padrão `2023-06-01`).
- Redige automaticamente `APIKey` via `ai.Secret` e `*ai.ProviderError`.
- Retry automático com backoff exponencial respeitando `Retry-After` em HTTP `429` e `5xx` (`529` incluído).

## Exemplo Completo

```go
provider, err := anthropic.New(
	anthropic.Config{
		APIKey:       os.Getenv("ANTHROPIC_API_KEY"),
		DefaultModel: "claude-sonnet-4-20250514",
	},
	anthropic.WithPromptCaching(true),
	anthropic.WithThinkingBudget(2048),
)
if err != nil {
	return err
}

resp, err := provider.Chat(ctx, ai.ChatRequest{
	Messages: []ai.Message{
		ai.SystemMessage("Responda em português."),
		ai.UserMessage("Explique goroutines."),
	},
})
```

## Referência da API

- `ProviderName = "anthropic"`, `DefaultBaseURL = "https://api.anthropic.com"`, `DefaultVersion = "2023-06-01"`.
- `Config`: `{APIKey, BaseURL, Version, DefaultModel, MaxRetries}`.
- `Option`: `WithHTTPClient`, `WithPromptCaching`, `WithThinkingBudget`, `WithMaxRetries`, `WithBaseDelay`, `WithVersion`.
- `New(cfg, opts...) (*Provider, error)`.
- `(*Provider) Name()`, `Chat(ctx, req)`, `Stream(ctx, req)`.
