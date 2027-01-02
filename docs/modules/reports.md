# `infra/reports`

Módulo de composição de relatórios HTML e renderização em PDF/PNG do **Promovaweb Go SDK**. Fornece `Composer`, `DefaultFuncMap`, CSS `@page`, `PDFOptions`, `ScreenshotOptions`, `Service` e `MemoryRenderer` para testes offline.

## Visão Geral e Casos de Uso

Use `infra/reports` quando precisar de:

- Gerar relatórios dinâmicos a partir de templates `html/template` com helpers prontos (`DefaultFuncMap`).
- Exportar tanto em **PDF** (com `@page`, margens e orientação) quanto em **PNG** (captura de tela/card).
- Testar a geração de relatórios offline com `MemoryRenderer` antes de ligar o driver [`cloudflare`](reports-cloudflare.md).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/reports
```

Driver opcional:

```bash
go get github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare
```

## Exemplos Completos de Código em Go

### 1. Compondo um relatório HTML com `MemoryRenderer`

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/infra/reports"
)

func main() {
	ctx := context.Background()
	renderer := reports.NewMemoryRenderer()
	svc := reports.NewService(renderer)

	html := `<h1>Relatório Mensal</h1><p>Total: {{.Total}}</p>`
	out, err := svc.RenderPDF(ctx, html, map[string]any{"Total": "R$ 12.500,00"}, reports.PDFOptions{})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("PDF gerado: %d bytes", len(out))
}
```

## Referência Completa da API

- `Composer` e `DefaultFuncMap`: renderização de templates HTML com funções utilitárias.
- `PDFOptions` e `ScreenshotOptions`: configuração de página, margens e viewport.
- `Service`: fachada de alto nível sobre o `Renderer`.
- `MemoryRenderer`: dublê em memória para testes rápidos e determinísticos.

## Testes Offline

```bash
go test -race ./infra/reports/...
```

## Links Relacionados

- Driver Cloudflare Browser Rendering: [`reports-cloudflare.md`](reports-cloudflare.md)
- Motor programático de PDF: [`pdf.md`](pdf.md)
- Código-fonte: [`infra/reports`](../../infra/reports/README.md)
