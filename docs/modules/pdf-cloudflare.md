# Módulo `pdf/renderer/cloudflare`

O módulo `github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare` implementa a interface `pdf.Renderer` sobre a **Cloudflare Browser Rendering REST API**, utilizando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/pdf`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/pdf` + biblioteca padrão pura.

---

## Arquitetura e Mapeamento de Endpoints

Todas as requisições enviam `Authorization: Bearer <APIToken>` e `Content-Type: application/json` contra `BaseURL` (padrão `https://api.cloudflare.com/client/v4`). O cliente HTTP padrão usa `Timeout` de `60s` (`DefaultTimeout`), podendo ser substituído via `Config.HTTPClient`.

- **`RenderPDF` (`POST /accounts/{AccountID}/browser-rendering/pdf`)**
  - Valida `pdf.HTMLInput` e `pdf.PDFOptions` antes de enviar a requisição.
  - Mapeia `HTML` ou `URL`, injeta `addStyleTag` quando `CSS != ""` e `gotoOptions.waitUntil` quando `WaitUntil != ""`.
  - Serializa `pdfOptions` com `format`, `landscape`, `printBackground`, `scale`, `margin` (`top`, `bottom`, `left`, `right`), `headerTemplate`, `footerTemplate`, `displayHeaderFooter`, `pageRanges` e `preferCSSPageSize`.
  - Retorna os bytes binários do PDF em respostas `2xx`.
- **`RenderScreenshot` (`POST /accounts/{AccountID}/browser-rendering/screenshot`)**
  - Valida `pdf.HTMLInput` e `pdf.ScreenshotOptions` antes de enviar a requisição.
  - Mapeia `HTML` ou `URL`, `addStyleTag` e `gotoOptions`.
  - Inclui `viewport` (`width`, `height`, `deviceScaleFactor`) quando algum valor positivo é informado e `screenshotOptions` (`fullPage`, `type`, `quality`, `omitBackground`).
  - Retorna os bytes binários da imagem em respostas `2xx`.

---

## Segurança e Redação de Credenciais

Respostas `4xx`/`5xx` são convertidas em `*APIError` (`StatusCode`, `Code`, `Message`), lendo o envelope de erro JSON da Cloudflare quando disponível e implementando `Unwrap() error` para `pdf.ErrRenderFailed`. Tanto `*APIError` quanto erros de transporte passam pela redação interna: qualquer ocorrência de `APIToken` é substituída por `[REDACTED]`.

---

## Testes Offline

```bash
cd infra/pdf/renderer/cloudflare && go vet ./... && go test -race -v ./...
```
