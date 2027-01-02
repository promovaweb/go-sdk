# `infra/reports`: Composição de Relatórios HTML/Template para PDF e Screenshots

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/reports.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/reports)

O pacote `reports` fornece um compositor baseado em `html/template` com funções auxiliares prontas (`DefaultFuncMap`), injeção de CSS base (`WithBaseCSS`), serviço de geração (`Service`) e interface `Renderer` plugável para gerar PDFs e screenshots — sem dependências externas.

## Visão Geral e Casos de Uso

Quando você já possui templates HTML completos (por exemplo, embutidos com `//go:embed`) e precisa preenchê-los com dados dinâmicos para gerar relatórios gerenciais, faturas ou capturas visuais, o `infra/reports` oferece uma camada enxuta e segura sobre `html/template`.

- **Templates embutidos ou em memória:** use `NewComposer(fsys, opts...)` para carregar arquivos de um `fs.FS` ou `NewComposerFromStrings(templates, opts...)` para testes e configurações dinâmicas.
- **Funções úteis out-of-the-box:** `DefaultFuncMap()` disponibiliza helpers comuns de formatação em templates, e `WithFuncMap` permite estendê-las.
- **Renderização desacoplada:** o `Service` combina `*Composer` e `Renderer` (`GeneratePDF` e `GenerateScreenshot`), facilitando a troca entre `infra/reports/renderer/cloudflare` em produção e `MemoryRenderer` em testes.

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
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).
- **Renderer opcional:** `github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare`.

---

## Arquitetura e Segurança

- **Auto-escape contextual:** por usar `html/template` (e não `text/template`), dados dinâmicos são escapados conforme o contexto HTML/atributo/URL, reduzindo riscos de XSS na renderização.
- **Validação explícita de entrada:** `HTMLInput.Validate()`, `PDFOptions.Validate()` e `ScreenshotOptions.Validate()` garantem que parâmetros inválidos falhem antes de consumir cota de renderização remota.
- **Testes sem rede:** `MemoryRenderer` registra chamadas em `GetPDFCalls()` e `GetScreenshotCalls()`, tornando os testes de integração do serviço rápidos e determinísticos.

---

## Exemplos de Uso

### 1. Setup Básico: Compositor em Memória e Geração de PDF

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/infra/reports"
)

func main() {
	composer, err := reports.NewComposerFromStrings(map[string]string{
		"fatura.html": `<h1>Fatura {{.Numero}}</h1><p>Cliente: {{.Cliente}}</p>`,
	}, reports.WithBaseCSS(`body { font-family: sans-serif; }`))
	if err != nil {
		panic(err)
	}

	renderer := &reports.MemoryRenderer{}
	svc := reports.NewService(composer, renderer)

	res, err := svc.GeneratePDF(context.Background(), "fatura.html", map[string]string{
		"Numero":  "2027-001",
		"Cliente": "Promovaweb",
	}, reports.DefaultPDFOptions())
	if err != nil {
		panic(err)
	}
	fmt.Printf("PDF gerado (%d bytes)\n", len(res.Data))
}
```

### 2. Uso Avançado: Funções Customizadas e Screenshot

```go
package main

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"github.com/promovaweb/go-sdk/infra/reports"
)

func main() {
	funcs := reports.DefaultFuncMap()
	funcs["upper"] = strings.ToUpper

	composer, err := reports.NewComposerFromStrings(map[string]string{
		"card.html": `<div>{{upper .Titulo}}</div>`,
	}, reports.WithFuncMap(template.FuncMap(funcs)))
	if err != nil {
		panic(err)
	}

	renderer := &reports.MemoryRenderer{}
	svc := reports.NewService(composer, renderer)

	res, err := svc.GenerateScreenshot(
		context.Background(),
		"card.html",
		map[string]string{"Titulo": "Resumo Diário"},
		reports.DefaultScreenshotOptions(),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Screenshot gerado (%d bytes), chamadas=%d\n", len(res.Data), len(renderer.GetScreenshotCalls()))
}
```

### 3. Integração com `embed.FS` e `infra/storage`

```go
package main

import (
	"bytes"
	"context"
	"io/fs"

	"github.com/promovaweb/go-sdk/infra/reports"
	"github.com/promovaweb/go-sdk/infra/storage"
)

func publicarRelatorio(ctx context.Context, templates fs.FS, renderer reports.Renderer, store storage.Driver, dados any) error {
	composer, err := reports.NewComposer(templates)
	if err != nil {
		return err
	}
	svc := reports.NewService(composer, renderer)
	res, err := svc.GeneratePDF(ctx, "relatorio.html", dados, reports.DefaultPDFOptions())
	if err != nil {
		return err
	}
	return store.Put(ctx, "relatorios/atual.pdf", bytes.NewReader(res.Data), storage.PutOptions{
		ContentType: "application/pdf",
	})
}
```

---

## Referência Completa da API

### Compositor

- `DefaultFuncMap() template.FuncMap`
- `ComposerOption`
- `WithFuncMap(funcs template.FuncMap) ComposerOption`
- `WithBaseCSS(css string) ComposerOption`
- `Composer`
- `NewComposer(fsys fs.FS, opts ...ComposerOption) (*Composer, error)`
- `NewComposerFromStrings(templates map[string]string, opts ...ComposerOption) (*Composer, error)`
- `(*Composer).Compose(templateName string, data any) (string, error)`
- `(*Composer).ComposeInput(templateName string, data any) (HTMLInput, error)`

### Serviço e Opções

- `Service`
- `NewService(composer *Composer, renderer Renderer) *Service`
- `(*Service).GeneratePDF(ctx context.Context, templateName string, data any, opts PDFOptions) (RenderResult, error)`
- `(*Service).GenerateScreenshot(ctx context.Context, templateName string, data any, opts ScreenshotOptions) (RenderResult, error)`
- `HTMLInput` com `Validate() error`
- `PDFOptions` com `DefaultPDFOptions() PDFOptions` e `Validate() error`
- `ScreenshotOptions` com `DefaultScreenshotOptions() ScreenshotOptions` e `Validate() error`
- `RenderResult`
- `Renderer` (interface)

### Double de Teste

- `PDFCall`
- `ScreenshotCall`
- `MemoryRenderer`: `RenderPDF`, `RenderScreenshot`, `GetPDFCalls`, `GetScreenshotCalls`, `Reset`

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
