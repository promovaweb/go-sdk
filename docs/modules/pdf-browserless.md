# Módulo `pdf/renderer/browserless`

O módulo `github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless` implementa a interface `pdf.Renderer` sobre a Browserless REST API (`/pdf`, `/screenshot` e `/content`), usando apenas a biblioteca padrão do Go e `github.com/promovaweb/go-sdk/infra/pdf`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/pdf` + stdlib pura.

---

## API Principal

- **Configuração (`Config`):**
  - `Endpoint`: URL base da instância Browserless (ex.: `http://localhost:3000` ou `https://chrome.browserless.io`).
  - `Token`: token opcional enviado via `?token=`, com redação automática em todos os erros.
  - `HTTPClient`: cliente HTTP opcional (cria cliente padrão com `Timeout` quando `nil`).
  - `Timeout`: tempo limite por requisição (padrão `60s` via `DefaultTimeout`).
- **Renderer (`New(cfg) (*Renderer, error)`):**
  - `RenderPDF(ctx, pdf.HTMLInput, pdf.PDFOptions) ([]byte, error)` — `POST {Endpoint}/pdf?token={Token}`.
  - `RenderScreenshot(ctx, pdf.HTMLInput, pdf.ScreenshotOptions) ([]byte, error)` — `POST {Endpoint}/screenshot?token={Token}`.
  - `FetchContent(ctx, url, waitUntil string) (string, error)` — `POST {Endpoint}/content?token={Token}` para captura de HTML renderizado de SPAs.
- **Erros (`APIError`):**
  - Expõe `StatusCode`, `Endpoint` e `Body` sempre com o `Token` redigido (`[REDACTED]`), nunca vazando credenciais em `Error()`.
  - Implementa `Unwrap() error` retornando `pdf.ErrRenderFailed`.

---

## Testes Offline

```bash
cd infra/pdf/renderer/browserless && go vet ./... && go test -race -v ./...
```
