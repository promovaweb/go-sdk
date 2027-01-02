# `infra/pdf/renderer/cloudflare`: Renderer de PDF e Screenshot via Cloudflare Browser Rendering

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare)

O pacote `cloudflare` implementa a interface `pdf.Renderer` usando a API REST do **Cloudflare Browser Rendering**, permitindo renderizar documentos PDF e screenshots em produção sem gerenciar instâncias locais de Chromium.

## Visão Geral e Casos de Uso

Manter navegadores headless em servidores de aplicação exige memória, CPU e manutenção de bibliotecas gráficas. Este renderer delega a renderização para a infraestrutura gerenciada do Cloudflare:

- **Drop-in para `infra/pdf`:** basta passar `*cloudflare.Renderer` para `doc.Render(ctx, renderer, opts)`.
- **Suporte a PDF e Screenshot:** implementa `RenderPDF` e `RenderScreenshot`.
- **Zero dependências externas além de `infra/pdf`:** utiliza `net/http` padrão da biblioteca do Go.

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
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare`
- **Versão mínima do Go:** `go 1.27`
- **Dependência principal:** `github.com/promovaweb/go-sdk/infra/pdf`

---

## Arquitetura e Segurança

- **Validação antecipada:** `New(cfg Config)` valida campos obrigatórios (`AccountID`, `APIToken`) antes de realizar requisições.
- **Erros estruturados:** falhas HTTP da API retornam `*APIError` com `Error()` e `Unwrap()`, preservando status e contexto sem vazar credenciais.
- **Client HTTP customizável:** permite injetar `*http.Client` próprio com timeouts e transportes de teste (`httptest`).
- **Contexto respeitado:** cancelamentos e deadlines do `context.Context` são propagados diretamente à requisição HTTP.

---

## Exemplos de Uso

### 1. Setup Básico: Inicialização e Renderização de PDF

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/infra/pdf"
	"github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare"
)

func main() {
	renderer, err := cloudflare.New(cloudflare.Config{
		AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		APIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		panic(err)
	}

	doc := pdf.NewDocument("Fatura Mensal").
		AddHeading(1, "Fatura Mensal").
		AddParagraph("Pagamento confirmado.")

	data, err := doc.Render(context.Background(), renderer, pdf.DefaultPDFOptions())
	if err != nil {
		panic(err)
	}
	fmt.Printf("PDF gerado: %d bytes\n", len(data))
}
```

### 2. Uso Avançado: Screenshot com Tratamento de `*APIError`

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/infra/pdf"
	"github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare"
)

func main() {
	renderer, err := cloudflare.New(cloudflare.Config{
		AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		APIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		panic(err)
	}

	input := pdf.HTMLInput{HTML: "<h1>Prévia</h1>"}
	img, err := renderer.RenderScreenshot(context.Background(), input, pdf.DefaultScreenshotOptions())
	if err != nil {
		var apiErr *cloudflare.APIError
		if errors.As(err, &apiErr) {
			fmt.Printf("Falha na API Cloudflare: %v\n", apiErr)
			return
		}
		panic(err)
	}
	fmt.Printf("Screenshot gerado: %d bytes\n", len(img))
}
```

### 3. Integração com `infra/storage` para Persistir o PDF

```go
package main

import (
	"bytes"
	"context"

	"github.com/promovaweb/go-sdk/infra/pdf"
	"github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare"
	"github.com/promovaweb/go-sdk/infra/storage"
)

func gerarEArquivar(ctx context.Context, r *cloudflare.Renderer, store storage.Driver, doc *pdf.Document) error {
	data, err := doc.Render(ctx, r, pdf.DefaultPDFOptions())
	if err != nil {
		return err
	}
	return store.Put(ctx, "pdfs/relatorio.pdf", bytes.NewReader(data), storage.PutOptions{
		ContentType: "application/pdf",
	})
}
```

---

## Referência Completa da API

### Configuração e Tipos

- `Config`: credenciais (`AccountID`, `APIToken`), endpoint base e `*http.Client` opcional.
- `APIError`: erro retornado em falhas HTTP com `Error() string` e `Unwrap() error`.
- `Renderer`: implementação de `pdf.Renderer`.

### Funções e Métodos

- `New(cfg Config) (*Renderer, error)`
- `(*Renderer).RenderPDF(ctx context.Context, input pdf.HTMLInput, opts pdf.PDFOptions) ([]byte, error)`
- `(*Renderer).RenderScreenshot(ctx context.Context, input pdf.HTMLInput, opts pdf.ScreenshotOptions) ([]byte, error)`

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/pdf/renderer/cloudflare && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
