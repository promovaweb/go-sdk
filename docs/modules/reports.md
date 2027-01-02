# Módulo `reports`

O módulo `github.com/promovaweb/go-sdk/infra/reports` oferece composição de templates HTML com `html/template` + `fs.FS` e contratos portáteis para geração de PDFs e screenshots, construído apenas com a biblioteca padrão do Go (`go 1.27`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/reports
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/reports`
- **Go:** `1.27+`
- **Dependências Go:** zero (biblioteca padrão pura).

---

## Contratos e Opções

- **`HTMLInput`**: aceita `HTML` ou `URL` (nunca ambos vazios), além de `WaitUntil`, `CSS` e `Title`. Validado via `Validate()`.
- **`PDFOptions`**: `Format` (`A4`, `Letter`, `Legal`; padrão `A4`), `Landscape`, `PrintBackground`, `Scale` (`0.1` a `2.0`), margens, `HeaderHTML`, `FooterHTML`, `DisplayHeaderFooter`, `PageRanges` e `PreferCSSPageSize`. Use `DefaultPDFOptions()` e `Validate()`.
- **`ScreenshotOptions`**: `Width`, `Height`, `FullPage`, `Type` (`png`, `jpeg`, `webp`; padrão `png`), `Quality` (`0..100`), `OmitBackground` e `DeviceScaleFactor`. Use `DefaultScreenshotOptions()` e `Validate()`.
- **`RenderResult`**: encapsula `Data`, `ContentType`, `Format`, `ByteSize` e `RenderedAt`.
- **`Renderer`**: interface com `RenderPDF(ctx, input, opts)` e `RenderScreenshot(ctx, input, opts)`.

---

## Composição e Serviço

- **`Composer`**:
  - `NewComposer(fsys fs.FS, opts ...ComposerOption)` carrega templates a partir de qualquer `fs.FS` (como `embed.FS` ou `fstest.MapFS`).
  - `NewComposerFromStrings(templates map[string]string, opts ...ComposerOption)` cria o compositor diretamente de strings em memória.
  - `DefaultFuncMap()` disponibiliza `formatBRL`, `formatMoney`, `formatDateBR`, `formatDateTimeBR`, `upper`, `lower`, `join`, `safeCSS` e `safeHTML`.
  - `WithFuncMap` e `WithBaseCSS` personalizam funções e estilos base (`DefaultBaseCSS` já inclui `@page { size: A4; margin: 16mm; }` e regras para impressão).
  - `Compose` retorna o HTML renderizado; `ComposeInput` retorna `HTMLInput` já com o CSS base injetado.
- **`Service`**:
  - `NewService(composer, renderer)` expõe `GeneratePDF` e `GenerateScreenshot`, retornando `RenderResult`.

---

## Testes Offline e Erros Sentinela

- **`MemoryRenderer`**: implementação thread-safe (`sync.RWMutex`) de `Renderer` para testes 100% offline. Registra chamadas em `PDFCalls` e `ScreenshotCalls`, permite injetar `PDFBytes`, `ScreenshotBytes` e `Err`, e devolve cabeçalhos válidos de PDF (`%PDF-1.4`) e PNG por padrão.
- **Erros sentinela**: `ErrEmptyInput`, `ErrInvalidTemplate`, `ErrInvalidOption` e `ErrRenderFailed`.
