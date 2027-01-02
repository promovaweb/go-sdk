# `infra/reports`: Composição de Relatórios HTML, PDF e Screenshots

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/reports.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/reports)

O pacote `reports` fornece composição de templates HTML com `html/template` + `fs.FS`, funções auxiliares prontas para formatação brasileira e contratos desacoplados para geração de PDFs e capturas de tela, construído apenas com a biblioteca padrão do Go (`go 1.27`, zero dependências externas no `go.mod`).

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
go get github.com/promovaweb/go-sdk/infra/reports
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/reports`
- **Versão mínima do Go:** `go 1.27`
- **Dependências Go:** nenhuma (biblioteca padrão pura).

---

## Arquitetura e Segurança

- **Escape automático:** utiliza `html/template`, protegendo dados dinâmicos contra XSS.
- **Validação estrita:** `HTMLInput.Validate()`, `PDFOptions.Validate()` e `ScreenshotOptions.Validate()` rejeitam entradas inválidas antes de chamar o renderer.
- **Testes 100% offline:** `MemoryRenderer` é *thread-safe*, registra chamadas (`PDFCalls`, `ScreenshotCalls`) e devolve payloads válidos de PDF e PNG.

---

## Exemplos de Uso

### 1. Compor Template HTML e Gerar PDF com `Service`

```go
package main

import (
	"context"
	"fmt"
	"testing/fstest"
	"time"

	"github.com/promovaweb/go-sdk/infra/reports"
)

func main() {
	fsys := fstest.MapFS{
		"fatura.html": &fstest.MapFile{
			Data: []byte(`<h1>{{ .Title }}</h1><p>{{ formatBRL .TotalCents }} em {{ formatDateBR .Date }}</p>`),
		},
	}

	composer, err := reports.NewComposer(fsys)
	if err != nil {
		panic(err)
	}

	renderer := &reports.MemoryRenderer{}
	svc := reports.NewService(composer, renderer)

	res, err := svc.GeneratePDF(context.Background(), "fatura.html", map[string]any{
		"Title":      "Fatura Mensal",
		"TotalCents": int64(123456),
		"Date":       time.Now(),
	}, reports.DefaultPDFOptions())
	if err != nil {
		panic(err)
	}

	fmt.Printf("PDF gerado: %d bytes (%s)\n", res.ByteSize, res.ContentType)
}
```

---

## Referência Completa da API

- **Contratos:** `HTMLInput`, `PDFOptions` (`DefaultPDFOptions()`), `ScreenshotOptions` (`DefaultScreenshotOptions()`), `RenderResult`, `Renderer`.
- **Composição:** `NewComposer(fsys, opts...)`, `NewComposerFromStrings(templates, opts...)`, `WithFuncMap`, `WithBaseCSS`, `DefaultBaseCSS`, `Compose`, `ComposeInput`.
- **Helpers (`DefaultFuncMap`):** `formatBRL`, `formatMoney`, `formatDateBR`, `formatDateTimeBR`, `upper`, `lower`, `join`, `safeCSS`, `safeHTML`.
- **Serviço e Testes:** `NewService(composer, renderer)` (`GeneratePDF`, `GenerateScreenshot`), `MemoryRenderer`.
- **Erros sentinela:** `ErrEmptyInput`, `ErrInvalidTemplate`, `ErrInvalidOption`, `ErrRenderFailed`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/reports && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
