# `reports`: Composição de Relatórios HTML, PDF e Screenshots

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/reports.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/reports)

O pacote `reports` fornece composição de templates HTML com `html/template` + `fs.FS`, funções auxiliares prontas para formatação brasileira e contratos desacoplados para geração de PDFs e capturas de tela, construído apenas com a biblioteca padrão do Go (`go 1.27`, zero dependências externas no `go.mod`).

---

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/reports
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/reports`
- **Versão mínima do Go:** `go 1.27`
- **Dependências Go:** nenhuma (biblioteca padrão pura).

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

## Principais Componentes

- **Contratos e Opções (`reports.go`)**:
  - `HTMLInput` (`HTML`, `URL`, `WaitUntil`, `CSS`, `Title`) com `Validate()`.
  - `PDFOptions` (`Format` A4/Letter/Legal, `Landscape`, `PrintBackground`, `Scale`, margens, cabeçalho/rodapé) com `DefaultPDFOptions()` e `Validate()`.
  - `ScreenshotOptions` (`Width`, `Height`, `FullPage`, `Type` png/jpeg/webp, `Quality`, `OmitBackground`, `DeviceScaleFactor`) com `DefaultScreenshotOptions()` e `Validate()`.
  - `RenderResult` (`Data`, `ContentType`, `Format`, `ByteSize`, `RenderedAt`).
  - Interface `Renderer` (`RenderPDF` e `RenderScreenshot`).
  - Erros sentinela: `ErrEmptyInput`, `ErrInvalidTemplate`, `ErrInvalidOption` e `ErrRenderFailed`.
- **Composição e Serviço (`composer.go`)**:
  - `NewComposer(fsys, opts...)` e `NewComposerFromStrings(templates, opts...)`.
  - `DefaultFuncMap()`: `formatBRL`, `formatMoney`, `formatDateBR`, `formatDateTimeBR`, `upper`, `lower`, `join`, `safeCSS` e `safeHTML`.
  - Opções `WithFuncMap` e `WithBaseCSS` (inclui `DefaultBaseCSS` com `@page { size: A4; margin: 16mm; }` e regras para impressão).
  - `Compose` e `ComposeInput` (injeta o CSS base automaticamente).
  - `Service` (`NewService`) com `GeneratePDF` e `GenerateScreenshot`.
- **Testes Offline (`memory.go`)**:
  - `MemoryRenderer` thread-safe (`sync.RWMutex`) para testes 100% offline, registrando chamadas (`PDFCalls`, `ScreenshotCalls`) e retornando cabeçalhos válidos de PDF e PNG por padrão.

---

## Exemplo Rápido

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

## Licença

Licenciado sob a Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

