# `infra/pdf/renderer/browserless`

Renderer Browserless para `infra/pdf`. Envia HTML gerado pelo `infra/pdf` para uma instância remota ou self-hosted do Browserless via HTTP API em Go puro.

## Visão Geral e Casos de Uso

- Ideal quando o container da aplicação Go deve permanecer leve (sem embutir Chromium).
- Centraliza a renderização de PDFs em um serviço dedicado com pool de abas gerenciado.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless
```

## Exemplo em Go

```go
package main

import (
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless"
)

func newRenderer() *browserless.Renderer {
	r, err := browserless.New(browserless.Config{
		Endpoint: os.Getenv("BROWSERLESS_URL"),
		Token:    os.Getenv("BROWSERLESS_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	return r
}
```

## Referência da API

- `Config`: `Endpoint`, `Token` e opções HTTP.
- `New(cfg Config, opts ...Option) (*Renderer, error)`: cria o renderer compatível com `infra/pdf`.

## Testes Offline

```bash
go test -race ./infra/pdf/renderer/browserless/...
```

## Links Relacionados

- Núcleo `infra/pdf`: [`pdf.md`](pdf.md)
- Renderer Chromium: [`pdf-chromium.md`](pdf-chromium.md)
- Renderer Cloudflare: [`pdf-cloudflare.md`](pdf-cloudflare.md)
