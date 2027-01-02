# `ai/provider/openai` — Provedor OpenAI (Chat, Streaming, Embeddings)

## Visão Geral e Casos de Uso

O pacote `ai/provider/openai` implementa `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` sobre a API OpenAI (`POST /chat/completions`, SSE streaming, tool calls, `response_format` e embeddings), usando apenas a biblioteca padrão do Go.

- **Termfy Go**: executa completions e embeddings com streaming sem SDKs externos pesados.
- **Full-Stack Go**: pluga o `*openai.Client` diretamente em `ai.NewRouter(...)` com fallback automático para outros provedores.
- **Laravel Go**: padroniza tratamento de erros transitórios via `APIError.Retryable()`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/provider/openai
```

Dependência interna: `github.com/promovaweb/go-sdk/ai`.

## Arquitetura e Segurança

- **Redação automática da `APIKey`**: a chave é armazenada como `ai.Secret` e `APIError.Error()` aplica `ai.RedactSecrets` sobre mensagens e erros encadeados.
- **Leitura limitada**: `maxErrorBodyBytes` (64 KiB) e `maxSSELineBytes` (1 MiB) evitam consumo excessivo de memória em respostas malformadas.
- **Retry seguro**: `APIError.Retryable()` identifica `429`, `500`, `502`, `503` e `504`.

## Exemplos Completos de Código em Go

### Exemplo 1: Inicializar cliente e registrar no `ai.Router`

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/ai/provider/openai"
)

func main() {
	client, err := openai.New(openai.Config{
		APIKey:       os.Getenv("OPENAI_API_KEY"),
		DefaultModel: "gpt-4o-mini",
	})
	if err != nil {
		panic(err)
	}

	router := ai.NewRouter(client)
	resp, err := router.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{ai.UserMessage("Diga olá em português.")},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Message.Text())
}
```

### Exemplo 2: Injetar `*http.Client` customizado

```go
package main

import (
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/ai/provider/openai"
)

func newClient(apiKey string) (*openai.Client, error) {
	return openai.New(
		openai.Config{APIKey: apiKey, DefaultModel: "gpt-4o-mini"},
		openai.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	)
}
```

## Referência Completa da API

### Constantes e erros sentinela

- `ProviderName = "openai"`.
- `DefaultBaseURL = "https://api.openai.com/v1"`.
- `ErrMissingAPIKey`, `ErrMissingModel`, `ErrEmptyInputs`.

### Tipos e construtores

- `Config`: `{APIKey, BaseURL, Organization, DefaultModel}`.
- `Option`: `WithHTTPClient(hc *http.Client)`.
- `New(cfg Config, opts ...Option) (*Client, error)`.
- `Client`: implementa `ai.Provider`, `ai.StreamProvider`, `ai.Embedder` (`Name()`, `Chat(ctx, req)`, ...).
- `APIError`: `{StatusCode, Type, Code, Param, Message, RequestID, Err}` com `Error()`, `Unwrap()`, `Retryable()`.

## Testes Offline

```bash
cd ai && go test -race ./provider/openai/...
```

- Aponte `Config.BaseURL` para um `httptest.NewServer` ou injete `WithHTTPClient` com `RoundTripper` em memória para testar chat, streaming SSE, embeddings e redação de segredos em `APIError`.
