# `reports/renderer/cloudflare` — Guia Técnico

Este guia detalha o funcionamento interno do submódulo `github.com/promovaweb/go-sdk/infra/reports/renderer/cloudflare`, que implementa `reports.Renderer` sobre a **Cloudflare Browser Rendering REST API** utilizando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/reports`.

---

## Arquitetura e Mapeamento de Endpoints

Todas as requisições enviam `Authorization: Bearer <APIToken>` e `Content-Type: application/json` contra `BaseURL` (padrão `https://api.cloudflare.com/client/v4`). O cliente HTTP padrão usa `Timeout` de `60s`, podendo ser substituído via `Config.HTTPClient`.

- **`RenderPDF` (`POST /accounts/{AccountID}/browser-rendering/pdf`)**
  - Valida `reports.HTMLInput` e `reports.PDFOptions` antes de enviar a requisição.
  - Mapeia `HTML` ou `URL`, injeta `addStyleTag` quando `CSS != ""` e `gotoOptions.waitUntil` quando `WaitUntil != ""`.
  - Serializa `pdfOptions` com `format`, `landscape`, `printBackground`, `scale`, `margin` (`top`, `bottom`, `left`, `right`), `headerTemplate`, `footerTemplate`, `displayHeaderFooter`, `pageRanges` e `preferCSSPageSize`.
  - Retorna os bytes binários do PDF em respostas `2xx`.
- **`RenderScreenshot` (`POST /accounts/{AccountID}/browser-rendering/screenshot`)**
  - Valida `reports.HTMLInput` e `reports.ScreenshotOptions` antes de enviar a requisição.
  - Mapeia `HTML` ou `URL`, `addStyleTag` e `gotoOptions`.
  - Inclui `viewport` (`width`, `height`, `deviceScaleFactor`) quando algum valor positivo é informado e `screenshotOptions` (`fullPage`, `type`, `quality`, `omitBackground`).
  - Retorna os bytes binários da imagem em respostas `2xx`.

---

## Segurança e Redação de Credenciais

Respostas `4xx`/`5xx` são convertidas em `*APIError` (`StatusCode`, `Code`, `Message`), lendo o envelope de erro JSON da Cloudflare quando disponível. Tanto `*APIError` quanto erros de transporte passam pela função interna de redação: qualquer ocorrência de `APIToken` é substituída por `[REDACTED]`.

---

## Estratégia de Testes Offline

A suíte em `infra/reports/renderer/cloudflare/cloudflare_test.go` utiliza `httptest.NewServer` em loopback para validar o driver sem chamadas externas:

- Validação de `Config` (`ErrMissingAccountID`, `ErrMissingAPIToken` e valores padrão).
- `RenderPDF` com HTML, CSS e todas as opções de `PDFOptions`.
- `RenderPDF` com `URL` e `WaitUntil`.
- `RenderScreenshot` com `Viewport`, `FullPage`, `Type: "jpeg"`, `Quality` e `OmitBackground`.
- Erros HTTP `401` e `500` garantindo que `APIToken` nunca vaza em `APIError`.
- Integração ponta a ponta com `reports.NewService(composer, cfRenderer)`.
- Execução concorrente sob `-race`.

Para executar a validação localmente:

```bash
cd infra/reports/renderer/cloudflare
go vet ./...
go test -race -v ./...
```
