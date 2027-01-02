# Usar `reports`

O módulo `github.com/promovaweb/go-sdk/infra/reports` fornece composição de templates HTML (`html/template` + `fs.FS`), formatação brasileira e contratos para renderização de PDF e screenshots (`go 1.27`, stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/reports
```

## Contratos Principais

- `HTMLInput` (`HTML`, `URL`, `WaitUntil`, `CSS`, `Title`) com `Validate()` (exige `HTML` ou `URL`).
- `PDFOptions` (`Format` A4/Letter/Legal, `Scale`, margens, cabeçalho/rodapé) com `DefaultPDFOptions()` e `Validate()`.
- `ScreenshotOptions` (`Width`, `Height`, `FullPage`, `Type` png/jpeg/webp, `Quality`, `DeviceScaleFactor`) com `DefaultScreenshotOptions()` e `Validate()`.
- `Renderer`: `RenderPDF(ctx, input, opts)` e `RenderScreenshot(ctx, input, opts)`.
- `RenderResult`: `Data`, `ContentType`, `Format`, `ByteSize`, `RenderedAt`.
- Erros sentinela: `ErrEmptyInput`, `ErrInvalidTemplate`, `ErrInvalidOption`, `ErrRenderFailed`.

## Composição e Serviço

- `NewComposer(fsys, opts...)` e `NewComposerFromStrings(templates, opts...)`.
- `DefaultFuncMap()`: `formatBRL`, `formatMoney`, `formatDateBR`, `formatDateTimeBR`, `upper`, `lower`, `join`, `safeCSS`, `safeHTML`.
- Opções: `WithFuncMap` e `WithBaseCSS` (`DefaultBaseCSS` já traz `@page { size: A4; margin: 16mm; }` e regras print-friendly).
- `NewService(composer, renderer)`: `GeneratePDF` e `GenerateScreenshot`.
- `MemoryRenderer`: renderer thread-safe em memória para testes offline com `fstest.MapFS`.

## Verificação

```bash
cd infra/reports && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
