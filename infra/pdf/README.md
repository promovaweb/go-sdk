# `infra/pdf`: Motor Programático de Construção de PDFs com HTML/CSS

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/pdf.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/pdf)

O pacote `pdf` fornece um builder programático fluente para construção de documentos PDF com layouts HTML/CSS customizáveis, regras `@page` prontas para impressão, escape seguro contra XSS e interface `Renderer` plugável — usando **apenas a biblioteca padrão do Go** (zero dependências externas).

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
go get github.com/promovaweb/go-sdk/infra/pdf
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/pdf`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Arquitetura e Segurança

- **Proteção contra XSS:** todo texto inserido nos blocos é escapado via `html.EscapeString`; URLs com esquema `javascript:` ou `vbscript:` são neutralizadas automaticamente.
- **Compilação determinística:** `BuildHTML` gera `HTMLInput` limpo com CSS `@page` pronto para impressão.
- **Renderers plugáveis:** escolha entre `infra/pdf/renderer/chromium`, `infra/pdf/renderer/browserless`, `infra/pdf/renderer/cloudflare` ou `MemoryRenderer` em testes offline.

---

## Exemplos de Uso

### 1. Construindo e Renderizando um Documento com Capa, Seção e Tabela

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/pdf"
)

func main() {
	doc := pdf.NewDocument("Relatório Mensal",
		pdf.WithHeader(`<div>Promovaweb</div>`),
		pdf.WithFooter(`<div>Página gerada automaticamente</div>`),
	).
		AddCover(pdf.Cover{Title: "Relatório Mensal", Subtitle: "Indicadores", Author: "Produto", Date: "02/01/2027"}).
		AddSection("Resumo",
			pdf.ParagraphBlock("Resultados consolidados do período."),
			pdf.CalloutBlock("success", "Meta atingida", "Crescimento de 18%."),
		).
		AddTable(pdf.Table{
			Headers: []string{"Métrica", "Valor"},
			Rows:    [][]string{{"Novos clientes", "142"}, {"Retenção", "96%"}},
			Align:   []string{"left", "right"},
			Striped: true,
			Footer:  []string{"Status", "Aprovado"},
		})

	renderer := pdf.NewMemoryRenderer()
	bytes, err := doc.Render(context.Background(), renderer, pdf.DefaultPDFOptions())
	if err != nil {
		panic(err)
	}
	fmt.Printf("PDF gerado (%d bytes)\n", len(bytes))
}
```

---

## Referência Completa da API

- **Builder (`Document`):** `NewDocument(title, opts...)`, `WithLayout`, `WithStylesheet`, `WithHeader`, `WithFooter`, `AddCover`, `AddSection`, `AddHeading`, `AddParagraph`, `AddColumns`, `AddTable`, `AddImage`, `AddCallout`, `AddDivider`, `AddPageBreak`, `AddRawHTML`, `BuildHTML`, `Render`.
- **Renderização:** `Renderer` (`RenderPDF`, `RenderScreenshot`), `PDFOptions`, `DefaultPDFOptions()`, `ScreenshotOptions`, `NewMemoryRenderer()`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/pdf && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
