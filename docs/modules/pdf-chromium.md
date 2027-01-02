# `infra/pdf/renderer/chromium`

Renderer local baseado em Chromium (Chrome/Playwright/Puppeteer) para `infra/pdf`. Renderiza HTML/CSS em PDF diretamente na máquina ou container onde a aplicação Go executa.

## Visão Geral e Casos de Uso

- Renderização de PDF sem custo por página e sem depender de serviços HTTP externos.
- Suporte completo a CSS moderno, fontes customizadas e `@page`.

## Instalação e Dependências de Servidor

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium
```

Instale o binário do Chromium no servidor ou imagem Docker:

- **Debian / Ubuntu**: `apt-get install -y chromium`
- **Alpine Linux**: `apk add chromium`
- **macOS (Homebrew)**: `brew install --cask chromium`

## Exemplo em Go

```go
package main

import (
	"log"

	"github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium"
)

func newLocalRenderer() *chromium.Renderer {
	r, err := chromium.New(chromium.Config{})
	if err != nil {
		log.Fatal(err)
	}
	return r
}
```

## Referência da API

- `Config`: caminho opcional do executável Chromium e flags de execução.
- `New(cfg Config) (*Renderer, error)`: cria o renderer compatível com `infra/pdf`.

## Testes Offline

```bash
go test -race ./infra/pdf/renderer/chromium/...
```

## Links Relacionados

- Núcleo `infra/pdf`: [`pdf.md`](pdf.md)
- Renderer Browserless: [`pdf-browserless.md`](pdf-browserless.md)
- Renderer Cloudflare: [`pdf-cloudflare.md`](pdf-cloudflare.md)
