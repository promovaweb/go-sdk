# Usar `pdf`

O módulo `github.com/promovaweb/go-sdk/infra/pdf` fornece um builder programático fluente para documentos PDF com HTML/CSS `@page`, escape contra XSS, interface `Renderer` plugável e `MemoryRenderer` thread-safe (`go 1.27`, stdlib pura, zero dependências externas).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/pdf
```

## Recursos Principais

- **Builder (`Document`):**
  - `NewDocument(title, WithLayout(...), WithStylesheet(...), WithHeader(...), WithFooter(...))`.
  - Métodos fluentes: `AddCover`, `AddSection`, `AddHeading`, `AddParagraph`, `AddColumns`, `AddTable`, `AddImage`, `AddCallout`, `AddDivider`, `AddPageBreak`, `AddRawHTML`.
  - `BuildHTML()` compila para `HTMLInput` determinístico com escape seguro contra XSS.
  - `Render(ctx, renderer, opts)` delega para qualquer implementação de `Renderer`.
- **Opções e Renderer:**
  - `DefaultPDFOptions()` (`FormatA4`, `FormatLetter`, `FormatLegal`) e `DefaultScreenshotOptions()` (`png`, `jpeg`, `webp`), ambos com `Validate()`.
  - `NewMemoryRenderer()` para testes 100% offline retornando `%PDF-1.4` e PNG válidos.
- **Erros:** `ErrEmptyDocument`, `ErrInvalidOption`, `ErrRenderFailed`.

## Verificação

```bash
cd infra/pdf && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
