# `infra/reports/renderer/cloudflare`

Driver Cloudflare Browser Rendering para `infra/reports`. Renderiza relatórios HTML em **PDF** ou **PNG** usando a API REST da Cloudflare em Go puro.

## Visão Geral e Casos de Uso

- Exportar dashboards, relatórios executivos e cards sociais a partir de templates HTML.
- Executar geração de PDF/PNG sem manter Chromium ou Playwright nos seus containers.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare
```

## Exemplo em Go

```go
package main

import (
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/reports"
	cfrep "github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare"
)

func newReportsService() *reports.Service {
	renderer, err := cfrep.New(cfrep.Config{
		AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		APIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	return reports.NewService(renderer)
}
```

## Referência da API

- `Config`: `AccountID`, `APIToken` e opções HTTP.
- `New(cfg Config, opts ...Option) (*Renderer, error)`: implementa o renderer usado por `reports.Service`.

## Testes Offline

```bash
go test -race ./infra/reports/renderer/cloudflare/...
```

## Links Relacionados

- Núcleo `infra/reports`: [`reports.md`](reports.md)
- PDF Cloudflare: [`pdf-cloudflare.md`](pdf-cloudflare.md)
