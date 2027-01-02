# `reports`

Módulo `github.com/promovaweb/go-sdk/infra/reports` (Go 1.27, biblioteca padrão pura) para composição de templates HTML (`html/template` + `fs.FS`), formatação brasileira e contratos de renderização de PDF e screenshots.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/reports
```

Renderer opcional (submódulo):

- `github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare` — Cloudflare Browser Rendering.

## Quando usar e integrações

Use `infra/reports` quando precisar gerar relatórios HTML print-friendly e exportá-los em PDF ou imagem com testes 100% offline via `MemoryRenderer`.

- **`core/brand`**: injete `b.ExportCSS()` em `WithBaseCSS` ou `HTMLInput.CSS` para aplicar tokens da marca nos relatórios.
- **`infra/storage`**: salve `RenderResult.Data` com `RenderResult.ContentType` no `Store` do tenant.
- **`infra/workflow`**: gere o relatório como uma etapa e compense removendo o arquivo se passos seguintes falharem.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/infra/reports"
)

func main() {
	composer, err := reports.NewComposerFromStrings(
		map[string]string{
			"resumo.html": `<h1>{{upper .Titulo}}</h1><p>Total: {{formatBRL .Total}}</p>`,
		},
		reports.WithBaseCSS(reports.DefaultBaseCSS),
	)
	if err != nil {
		log.Fatal(err)
	}

	renderer := reports.NewMemoryRenderer()
	svc := reports.NewService(composer, renderer)

	opts := reports.DefaultPDFOptions()
	opts.Format = "A4"

	res, err := svc.GeneratePDF(context.Background(), "resumo.html", map[string]any{
		"Titulo": "Relatório Mensal",
		"Total":  12500.50,
	}, opts)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("gerado: format=%s content_type=%s bytes=%d\n", res.Format, res.ContentType, res.ByteSize)
}
```

## API principal

### Erros sentinela

- `ErrEmptyInput` — `HTMLInput` sem `HTML` nem `URL`.
- `ErrInvalidTemplate` — erro ao analisar ou executar o template HTML.
- `ErrInvalidOption` — opção inválida em `PDFOptions` ou `ScreenshotOptions`.
- `ErrRenderFailed` — falha retornada pelo `Renderer`.

### Contratos e opções

- `HTMLInput`: `{HTML, URL, WaitUntil, CSS, Title}` com `Validate() error`.
- `PDFOptions`: `{Format (A4/Letter/Legal), Scale, margens, cabeçalho/rodapé}` com `DefaultPDFOptions()` e `Validate() error`.
- `ScreenshotOptions`: `{Width, Height, FullPage, Type (png/jpeg/webp), Quality, DeviceScaleFactor}` com `DefaultScreenshotOptions()` e `Validate() error`.
- `Renderer`:
  - `RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) (RenderResult, error)`
  - `RenderScreenshot(ctx context.Context, input HTMLInput, opts ScreenshotOptions) (RenderResult, error)`
- `RenderResult`: `{Data, ContentType, Format, ByteSize, RenderedAt}`.

### Composição e serviço

- `NewComposer(fsys fs.FS, opts ...ComposerOption) (*Composer, error)`
- `NewComposerFromStrings(templates map[string]string, opts ...ComposerOption) (*Composer, error)`
- `DefaultFuncMap() template.FuncMap`:
  - `formatBRL`, `formatMoney`, `formatDateBR`, `formatDateTimeBR`
  - `upper`, `lower`, `join`, `safeCSS`, `safeHTML`
- Opções de composer:
  - `WithFuncMap(funcs template.FuncMap)`
  - `WithBaseCSS(css string)` (`DefaultBaseCSS` inclui `@page { size: A4; margin: 16mm; }` e regras print-friendly)
- `NewService(composer *Composer, renderer Renderer) *Service`:
  - `GeneratePDF` e `GenerateScreenshot`
- `NewMemoryRenderer() *MemoryRenderer` — implementação thread-safe em memória para testes offline com `fstest.MapFS`.

## Persistência e verificação

Módulo *stateless* (sem migrations SQL nem `SQLStore`).

```bash
cd infra/reports && go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/reports/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/reports.md
