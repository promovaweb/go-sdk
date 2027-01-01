# 0006 Prévias gravadas no tooldocs, divisão de páginas e redação ampliada

Status: done

## Objetivo

Registrar os recursos entregues em `mcptest`, `tooldocs` e `MaskSensitiveText` para gravar e conferir prévias reais de confirmação contra servidor falso, gerar páginas Markdown limpas com divisão automática por grupo e ampliar a redação de segredos em erros externos.

## Requisitos

- R1: `mcptest` expõe `PreviewSample`, `RecordPreviews`, `UpdateCatalogPreviews` e `AssertPreviewsMatch`, e `tooldocs.Config.ExpectedPreviews` faz `Build`, `CheckFiles` e `AssertUpToDate` falharem quando a prévia em `tools.pt.json` divergir do texto real da ferramenta.
- R2: `tooldocs` entrega `DefaultMaxPageBytes` (400 KB), `Config.MaxPageBytes` e `RenderMarkdownFiles` com divisão automática por grupo, sumário agrupado começando pelo perfil padrão, omissão de colunas vazias e Markdown sem travessões.
- R3: `MaskSensitiveText` cobre também cabeçalhos `Cookie`/`Set-Cookie`, pares codificados em URL, tags XML, notação com seta (`[token] => ...` e `'api_key' => 'X'`) e JSON inteiro codificado em porcentagem.

## Uso

```bash
go test -race ./...
```

## Superfície

- `mcptest.PreviewSample`, `mcptest.RecordPreviews`, `mcptest.UpdateCatalogPreviews`, `mcptest.AssertPreviewsMatch`
- `tooldocs.DefaultMaxPageBytes`, `tooldocs.Config.MaxPageBytes`, `tooldocs.Config.ExpectedPreviews`, `tooldocs.RenderMarkdownFiles`
- `sdkmcp.MaskSensitiveText` (padrões adicionais de redação)

## HTTP

Nada muda.

## Variáveis

Nada muda.

## Erros

`tooldocs.Build`, `CheckFiles` e `AssertUpToDate` retornam erro quando uma prévia gravada diverge da prévia real produzida pela ferramenta.

## Testes

- [x] R1: TestRecordUpdateAndAssertPreviews: grava, atualiza e confere prévias reais contra servidor falso (`mcptest/preview_record_test.go`)
- [x] R1: TestRecordPreviewsErrors: cobre erros de gravação e divergência de prévia (`mcptest/preview_record_test.go`)
- [x] R1: TestToolDocsGenerateAndCheck: valida `ExpectedPreviews` em `Build`, `CheckFiles` e `AssertUpToDate` (`tooldocs/tooldocs_test.go`)
- [x] R2: TestRenderV021FormattingAndSplit: valida formatação Markdown, omissão de colunas vazias, sumário agrupado e divisão automática por grupo (`tooldocs/render_split_test.go`)
- [x] R3: TestMaskSensitiveTextMatrix: valida redação de `Cookie`/`Set-Cookie`, URL-encoded, XML e `[token] => ...` (`upstream_test.go`)
- [x] R3: TestMaskSensitiveTextArrowAndPercentJSON: valida redação de `'api_key' => 'X'` e JSON inteiro codificado em porcentagem (`upstream_test.go`)

## Tarefas

- [x] Implementar gravação e conferência de prévias reais em `mcptest` e `tooldocs`
- [x] Implementar divisão por grupo e limpeza do Markdown gerado em `tooldocs`
- [x] Ampliar padrões de redação em `MaskSensitiveText`

## Notas

- 2027-01-01: entregue na versão `v0.2.1` (com extensão de redação em `v0.3.0`).
