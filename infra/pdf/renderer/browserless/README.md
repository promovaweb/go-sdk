# `browserless`: Driver `pdf.Renderer` para a Browserless REST API

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless)

O pacote `browserless` implementa a interface `pdf.Renderer` (`github.com/promovaweb/go-sdk/infra/pdf`) sobre a **Browserless REST API** (`/pdf`, `/screenshot` e `/content`), usando **apenas a biblioteca padrão do Go** (zero dependências externas além de `infra/pdf`).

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/pdf` e biblioteca padrão do Go (sem dependências externas).

---

## Recursos Principais

- **`RenderPDF(ctx, input, opts)`:** envia `POST {Endpoint}/pdf?token={Token}` com `html`/`url`, `addStyleTag`, `gotoOptions` e `options` (`format`, `landscape`, `printBackground`, `scale`, `margin`, `headerTemplate`, `footerTemplate`, `displayHeaderFooter`, `pageRanges`, `preferCSSPageSize`).
- **`RenderScreenshot(ctx, input, opts)`:** envia `POST {Endpoint}/screenshot?token={Token}` com `html`/`url`, `viewport` e `options` (`fullPage`, `type`, `quality`, `omitBackground`).
- **`FetchContent(ctx, url, waitUntil)`:** envia `POST {Endpoint}/content?token={Token}` para capturar o HTML renderizado de páginas SPA.
- **Redação Automática de Token (`APIError`):** qualquer ocorrência do `Token` configurado na URL (`?token=`), no corpo de resposta ou em erros de transporte é substituída por `[REDACTED]`.
- **Thread-safe:** seguro para uso concorrente por múltiplas goroutines.

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/infra/pdf"
	"github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless"
)

func main() {
	renderer, err := browserless.New(browserless.Config{
		Endpoint: "http://localhost:3000", // ou https://chrome.browserless.io
		Token:    "seu-token-browserless",
		Timeout:  60 * time.Second,
	})
	if err != nil {
		panic(err)
	}

	doc := pdf.NewDocument("Fatura #1024").
		AddSection("Resumo", pdf.ParagraphBlock("Documento gerado via Browserless."))

	bytes, err := doc.Render(context.Background(), renderer, pdf.DefaultPDFOptions())
	if err != nil {
		panic(err)
	}
	fmt.Printf("PDF gerado (%d bytes)\n", len(bytes))
}
```

---

## Testes Offline

Os testes são 100% offline com `httptest.NewServer`:

```bash
cd infra/pdf/renderer/browserless && go vet ./... && go test -race -v ./...
```

---

## Arquitetura e Segurança

- **Isolamento de `go.mod`:** `infra/pdf/renderer/browserless` possui dependências isoladas para que o módulo principal permaneça enxuto.
- **Credenciais e transporte:** segredos e tokens devem ser fornecidos via variáveis de ambiente ou `core/vault`, nunca versionados em código.
- **Erros e timeouts:** chamadas externas respeitam `context.Context` e clientes HTTP injetáveis para timeouts previsíveis e testes offline com `httptest.NewServer`.
- **Conformidade de contrato:** Renderer Browserless HTTP para `infra/pdf`, intercambiável com implementações em memória nos testes unitários.

---

## Símbolos Exportados (Extraídos do Código)

- `const DefaultTimeout = 60 * time.Second`
- `type Config struct`
- `type APIError struct`
- `func (e *APIError) Error() string`
- `func (e *APIError) Unwrap() error`
- `type Renderer struct`
- `func New(cfg Config) (*Renderer, error)`
- `func (r *Renderer) RenderPDF(ctx context.Context, input pdf.HTMLInput, opts pdf.PDFOptions) ([]byte, error)`
- `func (r *Renderer) RenderScreenshot(ctx context.Context, input pdf.HTMLInput, opts pdf.ScreenshotOptions) ([]byte, error)`
- `func (r *Renderer) FetchContent(ctx context.Context, targetURL, waitUntil string) (string, error)`

---

## Migrations SQL

Este submódulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd infra/pdf/renderer/browserless && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/pdf/renderer/browserless` (`github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Config`, `APIError`, `Renderer`.
- **Construtores e funções:** `New`.
- **Métodos principais:** `Error`, `Unwrap`, `RenderPDF`, `RenderScreenshot`, `FetchContent`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/pdf/renderer/browserless && GOWORK=off go vet ./...
cd infra/pdf/renderer/browserless && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---


### Notas de Manutenção

- Ao adicionar novas opções `With*` ou métodos exportados, atualize este README no mesmo PR.
- Evite dependências externas desnecessárias para manter o tempo de compilação baixo.
- Prefira interfaces pequenas e doubles em memória para testes rápidos e confiáveis.
- Mantenha mensagens de erro claras, acionáveis e em conformidade com o padrão do SDK.
- Revise periodicamente os limites de timeout, tamanho de payload e concorrência.

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
