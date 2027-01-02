# `ai/provider/openrouter`: Provedor OpenRouter para `go-sdk/ai`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/ai/provider/openrouter.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/ai/provider/openrouter)

O pacote `openrouter` implementa um provedor isolado para a API OpenRouter (`https://openrouter.ai/api/v1`), satisfazendo 100% das interfaces `ai.Provider`, `ai.StreamProvider` e `ai.Embedder` definidas em `github.com/promovaweb/go-sdk/ai`.

Ele utiliza **apenas a biblioteca padrão do Go** (zero dependências externas além de `github.com/promovaweb/go-sdk/ai`) e oferece suporte nativo a cabeçalhos `HTTP-Referer` e `X-Title`, fallback automático via `FallbackModels`, streaming SSE, listagem de modelos (`/models`) e redação automática da `APIKey` em erros (`*APIError`).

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/ai/provider/openrouter
```

- **Módulo:** `github.com/promovaweb/go-sdk/ai/provider/openrouter`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/ai` e biblioteca padrão do Go.

---

## Arquitetura e Segurança

- **Fallback multi-modelo nativo:** `FallbackModels` é enviado no campo `"models"` em `/chat/completions`, permitindo resiliência automática entre provedores.
- **Redação da `APIKey`:** `*APIError` utiliza `ai.RedactSecrets` antes de expor mensagens de erro.
- **Classificação de retentativa:** `(*APIError).IsRetryable()` facilita backoff em falhas transitórias.

---

## Exemplos de Uso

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

## Referência Completa da API

| Símbolo | Descrição |
| --- | --- |
| `Config` | `APIKey`, `BaseURL` (padrão `https://openrouter.ai/api/v1`), `DefaultModel`, `SiteURL`, `AppTitle`, `FallbackModels` |
| `New(cfg Config, opts ...Option)` | Cria o cliente *thread-safe* |
| `WithHTTPClient(hc *http.Client)` | Injeta `*http.Client` customizado |
| `(*Client) Chat(ctx, ai.ChatRequest)` | Executa `/chat/completions` |
| `(*Client) Stream(ctx, ai.ChatRequest)` | Streaming SSE |
| `(*Client) Embed(ctx, ai.EmbedRequest)` | Executa embeddings |
| `(*Client) ListModels(ctx)` | Lista modelos disponíveis em `/models` |
| `*APIError` | `StatusCode`, `Code`, `Type`, `Message`, `Err`, `IsRetryable()`, `Unwrap()` |

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd ai/provider/openrouter && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
