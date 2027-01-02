# `infra/pdf`

Motor programático de geração de PDF do **Promovaweb Go SDK**. Compõe documentos estruturados (`Cover`, `Header`, `Footer`, `Section`, `Columns`, `Table`, `Image`, `Callout`, `PageBreak`) sobre layouts HTML/CSS customizáveis, com renderers plugáveis para [`browserless`](pdf-browserless.md), [`chromium`](pdf-chromium.md) e [`cloudflare`](pdf-cloudflare.md).

## Visão Geral e Casos de Uso

Use `infra/pdf` quando precisar de:

- Gerar faturas, contratos, propostas comerciais e laudos com capa, cabeçalho/rodapé e paginação limpa.
- Construir o documento em Go tipado sem concatenar HTML manualmente.
- Trocar o motor de renderização (Chromium local, Browserless ou Cloudflare Browser Rendering) sem alterar o gerador do documento.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/pdf
```

Renderers opcionais:

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare
```

## Exemplos Completos de Código em Go

### 1. Compondo um documento estruturado com `infra/pdf`

```go
package main

import (
	"github.com/promovaweb/go-sdk/infra/pdf"
)

func buildInvoice() *pdf.Document {
	doc := pdf.NewDocument("Fatura #1042")
	doc.Cover("Fatura #1042", "Cliente Exemplo Ltda.")
	doc.Section("Resumo", "Itens referentes à assinatura mensal.")
	doc.Table([]string{"Item", "Valor"}, [][]string{
		{"Plano Pro", "R$ 199,00"},
	})
	return doc
}
```

## Referência Completa da API

- Blocos de documento: `Cover`, `Header`, `Footer`, `Section`, `Columns`, `Table`, `Image`, `Callout`, `PageBreak`.
- Interface `Renderer`: contrato implementado pelos submódulos `browserless`, `chromium` e `cloudflare`.

## Testes Offline

```bash
go test -race ./infra/pdf/...
```

## Links Relacionados

- Renderer Browserless: [`pdf-browserless.md`](pdf-browserless.md)
- Renderer Chromium: [`pdf-chromium.md`](pdf-chromium.md)
- Renderer Cloudflare: [`pdf-cloudflare.md`](pdf-cloudflare.md)
- Relatórios HTML: [`reports.md`](reports.md)
- Código-fonte: [`infra/pdf`](../../infra/pdf/README.md)
