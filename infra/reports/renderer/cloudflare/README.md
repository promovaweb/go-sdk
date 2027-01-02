# `reports/renderer/cloudflare`: Driver Cloudflare Browser Rendering

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare)

O pacote `cloudflare` implementa a interface `reports.Renderer` sobre a **Cloudflare Browser Rendering REST API**, permitindo gerar PDFs e capturas de tela a partir de HTML ou URLs usando apenas a biblioteca padrão do Go (`go 1.27`, zero dependências externas).

---

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare`
- **Versão mínima do Go:** `go 1.27`
- **Dependências Go:** `github.com/promovaweb/go-sdk/infra/reports` e biblioteca padrão pura.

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

- **`Config`**: `AccountID`, `APIToken`, `BaseURL` (padrão `https://api.cloudflare.com/client/v4`), `HTTPClient` opcional e `Timeout` (padrão `60s`).
- **`New(cfg Config) (*Renderer, error)`**: valida `AccountID` (`ErrMissingAccountID`) e `APIToken` (`ErrMissingAPIToken`).
- **`Renderer.RenderPDF`**: envia `POST /accounts/{AccountID}/browser-rendering/pdf` com suporte a `html`/`url`, `addStyleTag`, `gotoOptions` e `pdfOptions`.
- **`Renderer.RenderScreenshot`**: envia `POST /accounts/{AccountID}/browser-rendering/screenshot` com suporte a `html`/`url`, `addStyleTag`, `gotoOptions`, `viewport` e `screenshotOptions`.
- **`APIError`**: encapsula `StatusCode`, `Code` e `Message` com redação automática do `APIToken` (`[REDACTED]`).

---

## Exemplo Rápido

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/infra/reports"
	"github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare"
)

func main() {
	composer, err := reports.NewComposerFromStrings(map[string]string{
		"fatura.html": `<h1>{{ .Title }}</h1><p>{{ formatBRL .TotalCents }}</p>`,
	})
	if err != nil {
		panic(err)
	}

	renderer, err := cloudflare.New(cloudflare.Config{
		AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		APIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		panic(err)
	}

	svc := reports.NewService(composer, renderer)
	res, err := svc.GeneratePDF(context.Background(), "fatura.html", map[string]any{
		"Title":      "Fatura Mensal",
		"TotalCents": int64(15990),
	}, reports.DefaultPDFOptions())
	if err != nil {
		panic(err)
	}

	fmt.Printf("PDF gerado: %d bytes (%s)\n", res.ByteSize, res.ContentType)
}
```

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/reports/renderer/cloudflare` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Renderer Cloudflare Browser Rendering para `infra/reports`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `type Config struct`
- `type APIError struct`
- `func (e *APIError) Error() string`
- `type Renderer struct`
- `func New(cfg Config) (*Renderer, error)`
- `func (r *Renderer) RenderPDF(ctx context.Context, input reports.HTMLInput, opts reports.PDFOptions) ([]byte, error)`
- `func (r *Renderer) RenderScreenshot(ctx context.Context, input reports.HTMLInput, opts reports.ScreenshotOptions) ([]byte, error)`

---

## Migrations SQL

Este submódulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/reports/renderer/cloudflare && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
