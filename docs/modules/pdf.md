# Módulo `pdf`

O módulo `github.com/promovaweb/go-sdk/infra/pdf` oferece um motor programático de construção de documentos PDF com layouts HTML/CSS customizáveis, regras `@page`, escape contra XSS, interface `Renderer` plugável e `MemoryRenderer` thread-safe para testes offline, usando apenas a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/pdf
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/pdf`
- **Go:** `1.27+`
- **Dependências:** nenhuma (stdlib pura).

---

## API Principal

- **Opções e Contrato (`options.go`):**
  - `HTMLInput { HTML, URL, CSS, WaitUntil, Title }` com `Validate()`.
  - `PDFOptions` (`Format` A4/Letter/Legal, `Landscape`, `PrintBackground`, `Scale`, `Margins`, `HeaderHTML`, `FooterHTML`, `DisplayHeaderFooter`, `PageRanges`, `PreferCSSPageSize`) + `DefaultPDFOptions()` + `Validate()`.
  - `ScreenshotOptions` (`Width`, `Height`, `FullPage`, `Type` png/jpeg/webp, `Quality`, `OmitBackground`, `DeviceScaleFactor`) + `DefaultScreenshotOptions()` + `Validate()`.
  - `Renderer`: `RenderPDF(ctx, HTMLInput, PDFOptions)` e `RenderScreenshot(ctx, HTMLInput, ScreenshotOptions)`.
- **Builder de Documentos (`document.go`):**
  - `NewDocument(title, opts...)` com `WithLayout`, `WithStylesheet`, `WithHeader`, `WithFooter`.
  - Blocos: `AddCover`, `AddSection`, `AddHeading`, `AddParagraph`, `AddColumns`, `AddTable`, `AddImage`, `AddCallout`, `AddDivider`, `AddPageBreak`, `AddRawHTML` (e construtores `*Block` para composição em seções/colunas).
  - `BuildHTML() (HTMLInput, error)` e `Render(ctx, renderer, opts) ([]byte, error)`.
- **Renderer em Memória (`memory.go`):**
  - `NewMemoryRenderer()` thread-safe retornando `%PDF-1.4` e PNG válidos por padrão, com `Calls()`, `Reset()`, `SetPDFResponse`, `SetScreenshotResponse` e `SetError`.
- **Erros (`errors.go`):**
  - `ErrEmptyDocument`, `ErrInvalidOption`, `ErrRenderFailed`.

---

## Testes Offline

```bash
cd infra/pdf && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
