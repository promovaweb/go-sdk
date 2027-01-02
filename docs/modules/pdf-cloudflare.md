# `infra/pdf/renderer/cloudflare`

Renderer Cloudflare Browser Rendering para `infra/pdf`. Envia HTML/CSS para a API REST da Cloudflare e recebe o PDF renderizado em Go puro, sem Chromium local.

## Visão Geral e Casos de Uso

- Geração de PDF serverless sob demanda usando Cloudflare Browser Rendering.
- Containers Go mínimos sem dependências nativas de navegador.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare
```

## Exemplo em Go

```go
package main

import (
	"log"
	"os"

	cfpdf "github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare"
)

func newCFRenderer() *cfpdf.Renderer {
	r, err := cfpdf.New(cfpdf.Config{
		AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		APIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	return r
}
```

## Referência da API

- `Config`: `AccountID`, `APIToken` e opções HTTP.
- `New(cfg Config, opts ...Option) (*Renderer, error)`: cria o renderer compatível com `infra/pdf`.

## Testes Offline

```bash
go test -race ./infra/pdf/renderer/cloudflare/...
```

## Links Relacionados

- Núcleo `infra/pdf`: [`pdf.md`](pdf.md)
- Relatórios Cloudflare: [`reports-cloudflare.md`](reports-cloudflare.md)
