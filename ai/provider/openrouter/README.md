# `ai/provider/openrouter`: Provedor OpenRouter para `go-sdk/ai`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/provider/openrouter.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/provider/openrouter)

O pacote `openrouter` implementa um provedor isolado para a API OpenRouter (`https://openrouter.ai/api/v1`), satisfazendo 100% das interfaces `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` definidas em `github.com/promovaweb/go-sdk/ai`.

Ele utiliza **apenas a biblioteca padrão do Go** (zero dependências externas além de `github.com/promovaweb/go-sdk/ai`) e oferece suporte nativo a cabeçalhos `HTTP-Referer` e `X-Title`, fallback automático via `FallbackModels`, streaming SSE, listagem de modelos (`/models`) e redação automática da `APIKey` em erros (`*APIError`).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/provider/openrouter
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/provider/openrouter`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Configuração e Uso

### 1. Chat Completion com Fallback e Headers de Identificação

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
		APIKey:       os.Getenv("OPENROUTER_API_KEY"),
		DefaultModel: "anthropic/claude-3.5-sonnet",
		SiteURL:      "https://sua-aplicacao.com",
		AppTitle:     "Sua Aplicacao",
		FallbackModels: []string{
			"anthropic/claude-3.5-sonnet",
			"openai/gpt-4o-mini",
		},
	})
	if err != nil {
		panic(err)
	}

	resp, err := client.Chat(context.Background(), ai.ChatRequest{
		Messages: []ai.Message{
			ai.SystemMessage("Responda de forma clara em português."),
			ai.UserMessage("Resuma os benefícios de um gateway multi-modelo."),
		},
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("[%s/%s] %s\n", resp.Provider, resp.Model, resp.Message.Text())
}
```

### 2. Streaming SSE

```go
ch, err := client.Stream(ctx, ai.ChatRequest{
	Model: "openai/gpt-4o-mini",
	Messages: []ai.Message{
		ai.UserMessage("Explique streaming SSE em duas frases."),
	},
})
if err != nil {
	return err
}

for chunk := range ch {
	if chunk.Err != nil {
		return chunk.Err
	}
	fmt.Print(chunk.Delta)
}
```

### 3. Listagem de Modelos (`/models`)

```go
models, err := client.ListModels(ctx)
if err != nil {
	return err
}
for _, m := range models {
	fmt.Printf("%s (contexto: %d)\n", m.ID, m.ContextLength)
}
```

---

## Referência Rápida

- **`Config`**:
  - `APIKey`: chave de autenticação obrigatória (`Authorization: Bearer ...`).
  - `BaseURL`: URL base da API (padrão: `https://openrouter.ai/api/v1`).
  - `DefaultModel`: modelo padrão usado quando `req.Model` está vazio.
  - `SiteURL`: enviado no header `HTTP-Referer` quando configurado.
  - `AppTitle`: enviado no header `X-Title` quando configurado.
  - `FallbackModels`: lista enviada no campo `"models"` em `/chat/completions`.
- **`New(cfg Config, opts ...Option) (*Client, error)`**: cria o cliente thread-safe.
- **`WithHTTPClient(hc *http.Client) Option`**: injeta um `*http.Client` customizado.
- **`*APIError`**: erro estruturado (`StatusCode`, `Code`, `Type`, `Message`, `Err`) com `IsRetryable()`, `Unwrap()` e redação automática da `APIKey` via `ai.RedactSecrets`.

---

## Testes Offline

```bash
cd ai/provider/openrouter && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

