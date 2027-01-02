# `infra/pdf`: Motor Programático de Construção de PDFs com HTML/CSS

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/pdf.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/pdf)

O pacote `pdf` fornece um builder programático fluente para construção de documentos PDF com layouts HTML/CSS customizáveis, regras `@page` prontas para impressão, escape seguro contra XSS e interface `Renderer` plugável — usando **apenas a biblioteca padrão do Go** (zero dependências externas).

## Visão Geral e Casos de Uso

Quando sua aplicação precisa gerar faturas, propostas comerciais, contratos, relatórios executivos, recibos ou documentos internos em PDF, escrever HTML manualmente e lidar com quebras de página, cabeçalhos, rodapés e escape de dados do usuário torna-se repetitivo e propenso a falhas de segurança.

O `infra/pdf` resolve esse problema separando a **composição estrutural do documento** da **infraestrutura de renderização**:

- **Composição fluente em Go:** monte documentos com capa (`Cover`), seções (`SectionBlock`), títulos (`HeadingBlock`), parágrafos (`ParagraphBlock`), colunas lado a lado (`ColumnsBlock`), tabelas estilizadas (`TableBlock`), imagens (`ImageBlock`), caixas de destaque (`CalloutBlock`), divisores (`DividerBlock`), quebras de página (`PageBreakBlock`) e HTML bruto controlado (`RawHTMLBlock`).
- **Portabilidade de renderer:** o mesmo `*Document` pode ser renderizado em produção via `infra/pdf/renderer/chromium`, `infra/pdf/renderer/browserless` ou `infra/pdf/renderer/cloudflare`, e validado em testes unitários com `NewMemoryRenderer()` sem subir navegador algum.
- **Zero dependências externas:** ideal para manter o binário leve e evitar acoplamento com drivers de browser no módulo de domínio.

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
- **Renderers opcionais (módulos separados):**
  - `github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium` (Chromium/Chrome headless local via CDP)
  - `github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless` (API remota Browserless)
  - `github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare` (Cloudflare Browser Rendering)

---

## Arquitetura e Segurança

- **Proteção contra XSS por padrão:** todo texto inserido nos blocos estruturados é escapado via `html.EscapeString`. URLs passadas em imagens ou links são sanitizadas, neutralizando esquemas perigosos como `javascript:` e `vbscript:`.
- **Sanitização de estilos e classes:** valores CSS e tokens de classe passam por `sanitizeCSSValue` e `sanitizeClassToken` antes de serem injetados no HTML final.
- **Compilação determinística:** `BuildHTML()` produz um `HTMLInput` validável (`Validate()`) com stylesheet base e regras `@page` prontas para impressão.
- **Separação de responsabilidades:** o `Document` não conhece HTTP, subprocessos ou credenciais. Ele apenas compila `HTMLInput` e delega a conversão em bytes para qualquer implementação de `Renderer`.
- **Atenção ao `RawHTMLBlock`:** use `AddRawHTML` / `RawHTMLBlock` apenas com markup confiável da própria aplicação. Nunca passe entrada não sanitizada de usuários diretamente para blocos brutos.
- **Testabilidade:** `MemoryRenderer` é seguro para uso concorrente, registra todas as chamadas recebidas (`Calls()`), permite injetar respostas (`SetPDFResponse`, `SetScreenshotResponse`) ou erros (`SetError`) e pode ser reiniciado com `Reset()`.

---

## Exemplos de Uso

### 1. Setup Básico: Documento com Capa, Seção e Tabela

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/pdf"
)

func main() {
	doc := pdf.NewDocument("Relatório Mensal",
		pdf.WithHeader(`<div style="font-size:10px;">Promovaweb</div>`),
		pdf.WithFooter(`<div style="font-size:10px;">Documento interno</div>`),
	).
		AddCover(pdf.Cover{
			Title:    "Relatório Mensal",
			Subtitle: "Indicadores Consolidados",
			Author:   "Equipe de Produto",
			Date:     "02/01/2027",
		}).
		AddSection("Resumo Executivo",
			pdf.ParagraphBlock("Resultados consolidados do período encerrado."),
			pdf.CalloutBlock("success", "Meta atingida", "Crescimento de 18% na receita recorrente."),
		).
		AddTable(pdf.Table{
			Headers: []string{"Métrica", "Valor"},
			Rows:    [][]string{{"Novos clientes", "142"}, {"Retenção", "96%"}},
			Align:   []string{"left", "right"},
			Striped: true,
			Footer:  []string{"Status", "Aprovado"},
		})

	renderer := pdf.NewMemoryRenderer()
	renderer.SetPDFResponse([]byte("%PDF-1.7 fake"))

	data, err := doc.Render(context.Background(), renderer, pdf.DefaultPDFOptions())
	if err != nil {
		panic(err)
	}
	fmt.Printf("PDF gerado com %d bytes\n", len(data))
}
```

### 2. Uso Avançado: Colunas, Quebra de Página, CSS Customizado e Validação

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/pdf"
)

func main() {
	customCSS := `
		body { font-family: sans-serif; color: #1e293b; }
		.highlight { background: #f1f5f9; padding: 12px; border-radius: 6px; }
	`

	doc := pdf.NewDocument("Proposta Comercial",
		pdf.WithStylesheet(customCSS),
	).
		AddHeading(1, "Proposta de Prestação de Serviços").
		AddColumns(
			[]pdf.Block{
				pdf.HeadingBlock(3, "Contratante"),
				pdf.ParagraphBlock("Empresa Exemplo Ltda."),
			},
			[]pdf.Block{
				pdf.HeadingBlock(3, "Contratada"),
				pdf.ParagraphBlock("Promovaweb Tecnologia."),
			},
		).
		AddDivider().
		AddPageBreak().
		AddHeading(2, "Anexo Técnico").
		AddRawHTML(`<div class="highlight">Escopo validado conforme contrato.</div>`)

	input, err := doc.BuildHTML()
	if err != nil {
		panic(err)
	}
	if err := input.Validate(); err != nil {
		panic(err)
	}

	opts := pdf.DefaultPDFOptions()
	opts.Landscape = false
	opts.PrintBackground = true
	if err := opts.Validate(); err != nil {
		panic(err)
	}

	renderer := pdf.NewMemoryRenderer()
	data, err := renderer.RenderPDF(context.Background(), input, opts)
	if err != nil {
		panic(err)
	}
	fmt.Printf("HTML (%d chars) renderizado em %d bytes\n", len(input.HTML), len(data))
}
```

### 3. Integração com `infra/storage` para Armazenamento do PDF Gerado

```go
package main

import (
	"bytes"
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/pdf"
	"github.com/promovaweb/go-sdk/infra/storage"
)

func gerarESalvar(ctx context.Context, renderer pdf.Renderer, store storage.Driver) error {
	doc := pdf.NewDocument("Recibo #1042").
		AddHeading(1, "Recibo de Pagamento").
		AddParagraph("Pagamento confirmado para o pedido #1042.").
		AddTable(pdf.Table{
			Headers: []string{"Item", "Total"},
			Rows:    [][]string{{"Plano Pro", "R$ 199,00"}},
			Align:   []string{"left", "right"},
		})

	data, err := doc.Render(ctx, renderer, pdf.DefaultPDFOptions())
	if err != nil {
		return fmt.Errorf("renderizar pdf: %w", err)
	}

	err = store.Put(ctx, "recibos/1042.pdf", bytes.NewReader(data), storage.PutOptions{
		ContentType: "application/pdf",
	})
	if err != nil {
		return fmt.Errorf("salvar pdf: %w", err)
	}
	return nil
}
```

---

## Referência Completa da API

### Construtores e Opções (`DocOption`)

- `NewDocument(title string, opts ...DocOption) *Document`
- `WithLayout(htmlTemplate string) DocOption`
- `WithStylesheet(css string) DocOption`
- `WithHeader(rawHTML string) DocOption`
- `WithFooter(rawHTML string) DocOption`

### Métodos do Builder (`*Document`)

- `AddBlock(blocks ...Block) *Document`
- `AddCover(c Cover) *Document`
- `AddSection(title string, blocks ...Block) *Document`
- `AddHeading(level int, text string) *Document`
- `AddParagraph(text string) *Document`
- `AddColumns(cols ...[]Block) *Document`
- `AddTable(t Table) *Document`
- `AddImage(img Image) *Document`
- `AddCallout(kind, title, body string) *Document`
- `AddDivider() *Document`
- `AddPageBreak() *Document`
- `AddRawHTML(rawHTML string) *Document`
- `BuildHTML() (HTMLInput, error)`
- `Render(ctx context.Context, renderer Renderer, opts PDFOptions) ([]byte, error)`

### Blocos e Tipos Estruturais

- `Block` (interface)
- `Cover`, `Table`, `Image`
- `CoverBlock(c Cover) Block`
- `SectionBlock(title string, blocks ...Block) Block`
- `HeadingBlock(level int, text string) Block`
- `ParagraphBlock(text string) Block`
- `ColumnsBlock(cols ...[]Block) Block`
- `TableBlock(t Table) Block`
- `ImageBlock(img Image) Block`
- `CalloutBlock(kind, title, body string) Block`
- `DividerBlock() Block`
- `PageBreakBlock() Block`
- `RawHTMLBlock(rawHTML string) Block`

### Renderização e Opções

- `Renderer` (interface de renderização de PDF/screenshot)
- `HTMLInput` com `Validate() error`
- `Margins`
- `PDFOptions` com `DefaultPDFOptions() PDFOptions` e `Validate() error`
- `ScreenshotOptions` com `DefaultScreenshotOptions() ScreenshotOptions` e `Validate() error`

### Double de Teste (`MemoryRenderer`)

- `NewMemoryRenderer() *MemoryRenderer`
- `MemoryCall`
- `SetPDFResponse(data []byte)`
- `SetScreenshotResponse(data []byte)`
- `SetError(err error)`
- `RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error)`
- `Calls() []MemoryCall`
- `Reset()`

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
