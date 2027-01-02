# `infra/pdf` — Geração Programática de PDF

Builder fluente em **Go puro (stdlib)** para compor documentos PDF estruturados (capa, cabeçalho, rodapé, seções, colunas, tabelas, imagens, callouts e quebras de página) compilados para HTML/CSS `@page` com escape contra XSS e interface `Renderer` plugável.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/pdf
```

Import path: `github.com/promovaweb/go-sdk/infra/pdf` (zero dependências externas).

Renderers opcionais (submódulos separados):

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare
```

## Quando Usar e Integrações

- **Faturas, contratos e laudos**: compor documentos tipados em Go sem concatenar HTML manualmente.
- **Renderização desacoplada**: trocar Chromium local, Browserless ou Cloudflare Browser Rendering sem mudar o gerador do documento.
- **Integrações recomendadas**:
  - `infra/storage`: salvar PDFs gerados em bucket ou disco local.
  - `infra/mail`: anexar bytes do PDF em e-mails transacionais (`mail.Attachment`).
  - `infra/reports`: gerar relatórios HTML complementares.

## Exemplo Completo de Uso

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/pdf"
)

func main() {
	doc := pdf.NewDocument("Fatura #1042",
		pdf.WithHeader("Acme Ltda."),
		pdf.WithFooter("Documento gerado automaticamente"),
	)
	doc.AddCover("Fatura #1042", "Cliente Exemplo Ltda.")
	doc.AddSection("Resumo")
	doc.AddParagraph("Itens referentes à assinatura mensal.")
	doc.AddTable(
		[]string{"Item", "Valor"},
		[][]string{{"Plano Pro", "R$ 199,00"}},
	)
	doc.AddCallout("info", "Pagamento via Pix ou boleto bancário.")
	doc.AddPageBreak()
	doc.AddHeading(2, "Observações")
	doc.AddParagraph("Em caso de dúvidas, entre em contato com o suporte.")

	opts := pdf.DefaultPDFOptions()
	renderer := pdf.NewMemoryRenderer()
	pdfBytes, err := doc.Render(context.Background(), renderer, opts)
	if err != nil {
		panic(err)
	}
	fmt.Printf("PDF gerado: %d bytes\n", len(pdfBytes))
}
```

## Principais Tipos, Opções e Erros

### Builder (`Document`)

- `NewDocument(title string, opts ...DocumentOption) *Document`:
  - `WithLayout(...)`
  - `WithStylesheet(...)`
  - `WithHeader(...)`
  - `WithFooter(...)`
- Métodos fluentes: `AddCover`, `AddSection`, `AddHeading`, `AddParagraph`, `AddColumns`, `AddTable`, `AddImage`, `AddCallout`, `AddDivider`, `AddPageBreak`, `AddRawHTML`.
- `BuildHTML()` — compila para `HTMLInput` determinístico com escape seguro contra XSS.
- `Render(ctx, renderer, opts)` — delega a renderização para qualquer `Renderer`.

### Opções e Renderer

- `DefaultPDFOptions()` — formatos `FormatA4`, `FormatLetter`, `FormatLegal` (possui `Validate()`).
- `DefaultScreenshotOptions()` — formatos `png`, `jpeg`, `webp` (possui `Validate()`).
- `NewMemoryRenderer()` — renderer thread-safe para testes 100% offline (retorna `%PDF-1.4` e PNG válidos).

### Erros Sentinela

- `ErrEmptyDocument` — documento sem blocos para renderizar.
- `ErrInvalidOption` — opção inválida em `Validate()`.
- `ErrRenderFailed` — falha retornada pelo `Renderer`.

## Verificação Offline

```bash
cd infra/pdf && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/pdf/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/pdf.md
