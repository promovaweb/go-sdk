# `pdf`: Motor Programático de Construção de PDFs com HTML/CSS e Renderer Plugável

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/pdf.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/pdf)

O pacote `pdf` fornece um builder programático fluente para construção de documentos PDF com layouts HTML/CSS customizáveis, regras `@page` prontas para impressão, escape seguro contra XSS e interface `Renderer` plugável — usando **apenas a biblioteca padrão do Go** (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/pdf
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/pdf`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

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

## Recursos Principais

- **Builder Fluente (`Document`):** construa documentos com `NewDocument(title, opts...)`, `AddCover`, `AddSection`, `AddHeading`, `AddParagraph`, `AddColumns`, `AddTable`, `AddImage`, `AddCallout`, `AddDivider`, `AddPageBreak` e `AddRawHTML`.
- **Layouts e Estilos Customizáveis:** personalize o template com `WithLayout`, adicione regras com `WithStylesheet` e configure `WithHeader` / `WithFooter`.
- **Segurança contra XSS:** todo texto inserido nos blocos é escapado com `html.EscapeString`, e URLs com esquema `javascript:` ou `vbscript:` são neutralizadas automaticamente.
- **Compilação Determinística (`BuildHTML`):** gera `HTMLInput` limpo com CSS `@page` pronto para impressão.
- **Interface `Renderer` Plugável:** abstrai a renderização de PDF (`RenderPDF`) e capturas de tela (`RenderScreenshot`) com opções validadas (`PDFOptions`, `ScreenshotOptions`).
- **Testes Offline (`MemoryRenderer`):** implementação thread-safe em memória que grava chamadas e retorna payloads `%PDF-1.4` e PNG válidos por padrão.

---

## Exemplos de Uso

### Construindo e Renderizando um Documento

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
		AddCover(pdf.Cover{
			Title:    "Relatório Mensal",
			Subtitle: "Indicadores de Desempenho",
			Author:   "Equipe de Produto",
			Date:     "02/01/2027",
		}).
		AddSection("Resumo",
			pdf.ParagraphBlock("Resultados consolidados do período."),
			pdf.CalloutBlock("success", "Meta atingida", "Crescimento de 18%."),
		).
		AddTable(pdf.Table{
			Headers: []string{"Métrica", "Valor"},
			Rows: [][]string{
				{"Novos clientes", "142"},
				{"Retenção", "96%"},
			},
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

## Testes

```bash
cd infra/pdf && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

MIT. Consulte o arquivo de licença na raiz do repositório.
