# `ai/provider/openrouter` — Provedor OpenRouter (Multi-Modelo e Fallback)

## Visão Geral e Casos de Uso

O pacote `ai/provider/openrouter` implementa `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` para a API OpenRouter (`https://openrouter.ai/api/v1`), permitindo acessar dezenas de modelos com uma única chave, enviar `HTTP-Referer` (`SiteURL`) e `X-Title` (`AppTitle`), configurar `FallbackModels` nativo e consultar preços em `GET /models`. É **stdlib pura**.

- **Termfy Go**: oferece troca rápida de modelo em CLIs e agentes sem gerenciar múltiplas chaves de API.
- **Full-Stack Go**: combina `FallbackModels` do OpenRouter com o fallback entre provedores do `ai.Router`.
- **Laravel Go**: lê `ModelInfo` e `ModelPricing` para exibir estimativas de custo e contexto disponível.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/provider/openrouter
```

Dependência interna: `github.com/promovaweb/go-sdk/ai`.

## Arquitetura e Segurança

- **Redação de credenciais**: `APIKey` é guardada em `ai.Secret`; `APIError.Error()` mascara segredos com `ai.RedactSecrets`.
- **Timeout e limites seguros**: `defaultHTTPTimeout` (`60s`), `maxSSELineBytes` (`1 MiB`) e `maxErrorBodyBytes` (`64 KiB`).
- **Classificação de retry**: `APIError.IsRetryable()` retorna `true` para `429`, `500`, `502`, `503` e `504`.

## Exemplos Completos de Código em Go

### Exemplo 1: Cliente OpenRouter com `FallbackModels`

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/openrouter"
)

func main() {
	client, err := openrouter.New(openrouter.Config{
		APIKey:         os.Getenv("OPENROUTER_API_KEY"),
		DefaultModel:   "openai/gpt-4o-mini",
		SiteURL:        "https://example.com",
		AppTitle:       "Meu App Go",
		FallbackModels: []string{"anthropic/claude-3.5-haiku"},
	})
	if err != nil {
		panic(err)
	}

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Olá!")},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Message.Text())
}
```

## Referência Completa da API

### Constantes e erros sentinela

- `ProviderName = "openrouter"`.
- `DefaultBaseURL = "https://openrouter.ai/api/v1"`.
- `ErrMissingAPIKey`, `ErrMissingModel`.

### Tipos e construtores

- `Config`: `{APIKey, BaseURL, DefaultModel, SiteURL, AppTitle, FallbackModels}`.
- `Option`: `WithHTTPClient(hc *http.Client)`.
- `New(cfg Config, opts ...Option) (*Client, error)`.
- `APIError`: `{StatusCode, Code, Type, Message, Err}` com `Error()`, `Unwrap()`, `IsRetryable()`.
- `ModelPricing`: `{Prompt, Completion, Request, Image}`.
- `ModelInfo`: `{ID, Name, Description, ContextLength, Pricing}`.
- `Client`: implementa `ai.Provider`, `ai.StreamProvider`, `ai.Embedder`.

## Testes Offline

```bash
cd ai && go test -race ./provider/openrouter/...
```

- Use `Config.BaseURL` apontando para `httptest.NewServer` para validar headers `HTTP-Referer`/`X-Title`, lista `FallbackModels` e redação de chave em `APIError`.
