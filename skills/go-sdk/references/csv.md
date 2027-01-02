# Referência: `csv` (`github.com/promovaweb/go-sdk/infra/csv`)

Módulo independente de biblioteca padrão pura do Go para importação e exportação de CSV em streaming com validação linha a linha e proteção contra CSV Formula Injection.

## Quando usar

- Importação de planilhas enviadas por usuários com cabeçalhos variados (use `Row.GetAny` para aliases).
- Arquivos exportados pelo Excel em português com `;` e BOM UTF-8 (detectados automaticamente quando `ReadOptions.Delimiter == 0`).
- Exportação de relatórios CSV seguros contra fórmulas maliciosas (`WriteOptions{SanitizeFormulas: true, IncludeBOM: true}`).

## API Principal

- `DetectDelimiter(sample []byte) rune`: retorna `,` ou `;` removendo BOM UTF-8 e ignorando aspas.
- `Import[T any](ctx context.Context, r io.Reader, opts ReadOptions, mapper func(Row) (T, error), sink func(context.Context, T) error) (ImportReport, error)`: processa em streaming, coleta `RowError` sem abortar o lote (salvo `StopOnError: true`) e respeita `MaxRows` e `ctx`.
- `Row`: campos `Line`, `Values`, `Raw`; métodos `Get(col)` e `GetAny(cols ...string)`.
- `RowError`: campos `Line`, `Field`, `Message`, `Err`; implementa `error` e `Unwrap()`.
- `ImportReport`: campos `TotalRows`, `Imported`, `Skipped`, `Errors`.
- `SanitizeCell(v string) string`: prefixa com `'` células iniciadas por `=`, `+`, `-`, `@`, `\t` ou `\r`.
- `Export[T any](ctx context.Context, w io.Writer, headers []string, items []T, rowFn func(T) []string, opts WriteOptions) error`: exporta com suporte a `Delimiter`, `IncludeBOM`, `SanitizeFormulas` e `UseCRLF`.

## Boas práticas

- Sempre habilite `SanitizeFormulas: true` ao exportar dados fornecidos por usuários finais.
- Use `IncludeBOM: true` e `Delimiter: ';'` quando o público-alvo abrir o arquivo diretamente no Excel em português.
- Defina `MaxRows` em endpoints HTTP de upload para limitar uso de recursos.
